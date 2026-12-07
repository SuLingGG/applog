// Package ingest 实现 appdpi 的 HTTP 日志投递端。
package ingest

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/suling/applog/internal/model"
	"github.com/suling/applog/internal/store"
)

// Ingestor 是入库接口，便于测试替换。
type Ingestor interface {
	Ingest(context.Context, []*model.Record, []model.Reject, store.BatchMeta) (store.IngestResult, error)
}

// Handler 处理 POST /v1/ingest。
type Handler struct {
	st      Ingestor
	token   string
	maxBody int64
	maxLine int
}

// New 构造 ingest handler。
func New(st Ingestor, token string, maxBodyBytes int64) *Handler {
	if maxBodyBytes <= 0 {
		maxBodyBytes = 64 << 20
	}
	return &Handler{st: st, token: token, maxBody: maxBodyBytes, maxLine: 1 << 20}
}

// Register 注册路由。
func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("POST /v1/ingest", h)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	if h.token != "" {
		got := bearer(r)
		if subtle.ConstantTimeCompare([]byte(got), []byte(h.token)) != 1 {
			writeErr(w, http.StatusUnauthorized, "Bearer token 错误")
			return
		}
	}
	ct := r.Header.Get("Content-Type")
	if ct != "" && !strings.HasPrefix(ct, "application/x-ndjson") &&
		!strings.HasPrefix(ct, "application/json") && !strings.HasPrefix(ct, "text/plain") {
		writeErr(w, http.StatusUnsupportedMediaType, "Content-Type 必须是 application/x-ndjson")
		return
	}

	body := http.MaxBytesReader(w, r.Body, h.maxBody)
	var reader io.Reader = body
	encoding := r.Header.Get("Content-Encoding")
	if strings.Contains(strings.ToLower(encoding), "gzip") {
		zr, err := gzip.NewReader(body)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "gzip 解压失败")
			return
		}
		defer zr.Close()
		reader = zr
	} else {
		// 有的客户端不写 Content-Encoding 但发了 gzip 魔数，按魔数兜底。
		br := bufio.NewReaderSize(body, 64<<10)
		if magic, err := br.Peek(2); err == nil && magic[0] == 0x1f && magic[1] == 0x8b {
			zr, err := gzip.NewReader(br)
			if err != nil {
				writeErr(w, http.StatusBadRequest, "gzip 解压失败")
				return
			}
			defer zr.Close()
			reader = zr
			encoding = "gzip"
		} else {
			reader = br
		}
	}

	counter := &countingReader{r: reader}
	recs := make([]*model.Record, 0, 64)
	var rejects []model.Reject
	br := bufio.NewReaderSize(counter, 256<<10)
	lines := 0
	for {
		line, err := readLine(br, h.maxLine)
		if len(line) > 0 {
			if len(strings.TrimSpace(string(line))) > 0 {
				lines++
				rec, perr := model.ParseLine(line)
				if perr != nil {
					rejects = append(rejects, model.Reject{Line: string(line), Reason: perr.Error()})
				} else {
					recs = append(recs, rec)
				}
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			var mbe *http.MaxBytesError
			if errors.As(err, &mbe) {
				writeErr(w, http.StatusRequestEntityTooLarge, "请求体超过上限")
				return
			}
			writeErr(w, http.StatusBadRequest, "读取请求体失败: "+err.Error())
			return
		}
	}

	meta := store.BatchMeta{
		RemoteAddr:      r.RemoteAddr,
		ContentEncoding: encoding,
		BytesReceived:   counter.n,
		Lines:           lines,
		ReceivedAt:      started.UTC(),
	}
	res, err := h.st.Ingest(r.Context(), recs, rejects, meta)
	if err != nil {
		log.Printf("ingest 失败 remote=%s lines=%d bytes=%d: %v", r.RemoteAddr, lines, counter.n, err)
		// 503 让 appdpi 保留 spool 并重试；数据库恢复后补发成功。
		writeErr(w, http.StatusServiceUnavailable, "入库失败，请稍后重试")
		return
	}
	log.Printf("ingest ok remote=%s lines=%d accepted=%d dup=%d rejected=%d expired=%d bytes=%d dur=%s",
		r.RemoteAddr, lines, res.Accepted, res.Duplicates, res.Rejected, res.Expired,
		counter.n, time.Since(started).Round(time.Millisecond))
	writeJSON(w, http.StatusOK, res)
}

// readLine 读取一行（含换行符），超长时按上限截断并返回错误。
func readLine(br *bufio.Reader, limit int) ([]byte, error) {
	var buf []byte
	for {
		chunk, err := br.ReadSlice('\n')
		if len(buf)+len(chunk) > limit {
			// 丢弃该行剩余部分，返回错误让调用方拒绝这一行。
			for err == nil {
				_, err = br.ReadSlice('\n')
			}
			return buf, fmt.Errorf("单行超过 %d 字节", limit)
		}
		buf = append(buf, chunk...)
		if err == bufio.ErrBufferFull {
			continue
		}
		return buf, err
	}
}

type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return normalizeToken(strings.TrimSpace(h[7:]))
	}
	return ""
}

// normalizeToken 兼容 appdpi c0596ca 的已知缺陷：HTTP 请求的 Authorization
// 头缺少结尾 CRLF，值会与下一行 "Connection: close" 粘在一起。
// 正常客户端不受影响；上游修复后可以删除本函数。
func normalizeToken(v string) string {
	lower := strings.ToLower(v)
	if i := strings.LastIndex(lower, "connection:"); i >= 0 {
		if rest := strings.TrimSpace(lower[i+len("connection:"):]); rest == "close" || rest == "keep-alive" {
			return strings.TrimSpace(v[:i])
		}
	}
	return v
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
