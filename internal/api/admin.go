package api

import (
	"context"
	"log"
	"net"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/suling/applog/internal/store"
)

// handleAdminStatus 返回后台概览；只读，不包含业务明细和密钥。
func (s *Server) handleAdminStatus(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	m, err := s.st.Metrics(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "查询系统指标失败")
		return
	}
	counts, err := s.st.AdminCounts(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "查询管理计数失败")
		return
	}
	devices, err := s.st.Devices(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "查询数据源失败")
		return
	}
	active := 0
	for _, d := range devices {
		if now.Sub(d.LastSeen) <= 24*time.Hour {
			active++
		}
	}
	lastErrors, err := s.st.AdminLastErrors(r.Context(), 5)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "查询死信失败")
		return
	}
	var lag int64
	if m.LastReceivedAt != nil {
		lag = int64(now.Sub(*m.LastReceivedAt).Seconds())
		if lag < 0 {
			lag = 0
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"generated_at":   now,
		"version":        buildVersion(),
		"uptime_seconds": int64(now.Sub(s.startedAt).Seconds()),
		"db_size_bytes":  m.DBSizeBytes,
		"ingest": map[string]any{
			"batches":          m.IngestBatches,
			"errors":           m.IngestErrors,
			"last_received_at": m.LastReceivedAt,
			"lag_seconds":      lag,
			"recent_errors":    lastErrors,
		},
		"partitions": m.Partitions,
		"senders": map[string]any{
			"total":  len(devices),
			"active": active,
		},
		"users": map[string]any{
			"total":    counts.Users,
			"admins":   counts.Admins,
			"disabled": counts.DisabledUsers,
		},
		"reports": map[string]any{
			"total":  counts.Reports,
			"failed": counts.ReportsFailed,
		},
		"export_jobs": map[string]any{
			"total":   counts.ExportJobs,
			"pending": counts.ExportPending,
			"failed":  counts.ExportFailed,
		},
		"retention": map[string]any{
			"flow_days":     s.cfg.RetentionFlowDays,
			"snapshot_days": s.cfg.RetentionSnapshotDays,
		},
	})
}

// handleAdminJobs 返回所有用户的报表与导出任务；管理员视角。
func (s *Server) handleAdminJobs(w http.ResponseWriter, r *http.Request) {
	reports, err := s.st.ListReports(r.Context(), "", true)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "查询报表任务失败")
		return
	}
	exports, err := s.st.ListExportJobs(r.Context(), "", true, 200)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "查询导出任务失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reports": reports, "exports": exports})
}

func buildVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

// handleAdminStorage 返回分区覆盖范围、保留期与死信计数。
func (s *Server) handleAdminStorage(w http.ResponseWriter, r *http.Request) {
	spans, err := s.st.TableSpans(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "查询分区失败")
		return
	}
	m, err := s.st.Metrics(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "查询存储指标失败")
		return
	}
	counts, err := s.st.AdminCounts(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "查询死信计数失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"db_size_bytes": m.DBSizeBytes,
		"partitions":    m.Partitions,
		"tables":        spans,
		"ingest_errors": counts.IngestErrors,
		"retention": map[string]any{
			"flow_days":     s.cfg.RetentionFlowDays,
			"snapshot_days": s.cfg.RetentionSnapshotDays,
		},
	})
}

// handleAdminMaintenance 执行一次分区补齐/过期删除/死信清理；低频且只允许单实例。
func (s *Server) handleAdminMaintenance(w http.ResponseWriter, r *http.Request) {
	if !s.maintenanceMu.TryLock() {
		writeErr(w, http.StatusConflict, "维护任务正在执行")
		return
	}
	defer s.maintenanceMu.Unlock()
	now := time.Now().UTC()
	if err := s.st.Maintain(r.Context(), now); err != nil {
		s.audit(r, "maintenance", "partitions", "error", err.Error())
		writeErr(w, http.StatusInternalServerError, "维护失败")
		return
	}
	if err := s.st.CleanupExpired(r.Context(), now); err != nil {
		s.audit(r, "maintenance", "dead_letters", "error", err.Error())
		writeErr(w, http.StatusInternalServerError, "清理死信失败")
		return
	}
	s.audit(r, "maintenance", "partitions,dead_letters", "ok", "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "ran_at": now})
}

// handleAdminAudit 返回最近管理操作；action 可选过滤。
func (s *Server) handleAdminAudit(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	rows, err := s.st.ListAudit(r.Context(), strings.TrimSpace(r.URL.Query().Get("action")), limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "查询审计失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": rows})
}

func (s *Server) audit(r *http.Request, action, target, result, detail string) {
	c := claimsFrom(r)
	s.auditAs(c.Sub, clientIP(r), action, target, result, detail)
}

func (s *Server) auditAs(username, ip, action, target, result, detail string) {
	if username == "" {
		username = "-"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	e := store.AuditEntry{
		Username: username,
		Action:   action,
		Target:   target,
		IP:       ip,
		Result:   result,
		Detail:   detail,
	}
	if err := s.st.AddAudit(ctx, e); err != nil {
		log.Printf("写审计失败: %v", err)
	}
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := strings.IndexByte(xff, ','); i >= 0 {
			xff = xff[:i]
		}
		if ip := strings.TrimSpace(xff); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
