package api

import (
	"net/http"
	"runtime/debug"
	"time"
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
