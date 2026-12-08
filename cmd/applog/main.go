// applog 是 appdpi 日志的接收、存储与查询服务。
//
// 一个二进制同时承担 ingest 与管理 API；生产环境在前面放 nginx 终止 TLS。
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/suling/applog/internal/api"
	"github.com/suling/applog/internal/config"
	"github.com/suling/applog/internal/ingest"
	"github.com/suling/applog/internal/store"
)

func main() {
	time.Local = time.UTC // 服务端统一 UTC，API/日志不受宿主机时区影响
	var (
		listen  = flag.String("listen", "", "监听地址，默认 $APPLOG_LISTEN 或 :8080")
		dsn     = flag.String("dsn", "", "PostgreSQL DSN，默认 $APPLOG_DSN")
		webDir  = flag.String("web-dir", "", "前端 dist 目录，默认 $APPLOG_WEB_DIR 或 web/dist")
		noServe = flag.Bool("migrate-only", false, "只执行迁移和分区维护，然后退出")
	)
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("配置错误: %v", err)
	}
	if *listen != "" {
		cfg.Listen = *listen
	}
	if *dsn != "" {
		cfg.DSN = *dsn
	}
	if *webDir != "" {
		cfg.WebDir = *webDir
	}
	log.Printf("applog 启动: listen=%s dsn=%s web=%s", cfg.Listen, redactDSN(cfg.DSN), cfg.WebDir)
	if cfg.IngestToken == "" {
		log.Printf("警告: APPLOG_INGEST_TOKEN 为空，/v1/ingest 不校验 Bearer token（仅建议开发环境）")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	st, err := store.Open(ctx, store.Options{
		DSN:                   cfg.DSN,
		RetentionFlowDays:     cfg.RetentionFlowDays,
		RetentionSnapshotDays: cfg.RetentionSnapshotDays,
	})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		log.Fatalf("迁移失败: %v", err)
	}
	if err := st.EnsureBootstrapAdmin(ctx, cfg.AdminUser, cfg.AdminPass); err != nil {
		log.Fatalf("初始化管理员失败: %v", err)
	}
	if err := st.Maintain(ctx, time.Now().UTC()); err != nil {
		log.Fatalf("初始化分区失败: %v", err)
	}
	if *noServe {
		log.Printf("迁移完成")
		return
	}
	go st.RunMaintenance(ctx, cfg.MaintenanceEvery)

	mux := http.NewServeMux()
	ingest.New(st, cfg.IngestToken, cfg.MaxBodyBytes).Register(mux)
	apiSrv := api.New(cfg, st)
	apiSrv.Register(mux)
	go apiSrv.StartReportScheduler(ctx)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		code := http.StatusOK
		body := map[string]any{"ok": true, "time": time.Now().UTC()}
		if err := st.Ping(r.Context()); err != nil {
			code = http.StatusServiceUnavailable
			body = map[string]any{"ok": false, "error": err.Error()}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(body)
	})
	mux.Handle("/", api.SPAHandler(cfg.WebDir))

	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           logRequests(mux),
		ReadHeaderTimeout: 10 * time.Second,
		// ingest 可能传较大的 gzip 批量，读超时放宽。
		ReadTimeout:  120 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("HTTP 监听 %s", cfg.Listen)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP 服务失败: %v", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Printf("收到退出信号，正在关闭")
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Printf("已退出")
}

func redactDSN(dsn string) string {
	// 只隐藏 password 段，便于日志里定位库。
	if i := len(dsn); i > 0 {
		if j := indexByte(dsn, '@'); j > 0 {
			if k := lastIndexByte(dsn[:j], ':'); k > 0 {
				return dsn[:k+1] + "***" + dsn[j:]
			}
		}
	}
	return dsn
}

func indexByte(s string, c byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}

func lastIndexByte(s string, c byte) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == c {
			return i
		}
	}
	return -1
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		if r.URL.Path != "/healthz" {
			log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, time.Since(start).Round(time.Millisecond))
		}
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}
