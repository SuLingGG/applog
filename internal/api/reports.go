package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/suling/applog/internal/store"
)

func (s *Server) handleListReports(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r)
	rows, err := s.st.ListReports(r.Context(), c.Sub, c.Role == "admin")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "查询报表任务失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": rows})
}

func (s *Server) handleCreateReport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name          string `json:"name"`
		IntervalHours int    `json:"interval_hours"`
		Webhook       string `json:"webhook"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求体不是合法 JSON")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "名称不能为空")
		return
	}
	if req.IntervalHours < 1 {
		req.IntervalHours = 24
	}
	if req.Webhook != "" && !strings.HasPrefix(req.Webhook, "http://") && !strings.HasPrefix(req.Webhook, "https://") {
		writeErr(w, http.StatusBadRequest, "webhook 必须是 http(s) URL")
		return
	}
	item, err := s.st.CreateReport(r.Context(), claimsFrom(r).Sub, req.Name, "summary", "{}", req.IntervalHours, req.Webhook)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "创建报表任务失败")
		return
	}
	s.audit(r, "report_create", item.Name, "ok", "")
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleDeleteReport(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	c := claimsFrom(r)
	if err := s.st.DeleteReport(r.Context(), id, c.Sub, c.Role == "admin"); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, store.ErrReportNotFound) {
			status = http.StatusNotFound
		}
		writeErr(w, status, "删除报表任务失败")
		return
	}
	s.audit(r, "report_delete", strconv.FormatInt(id, 10), "ok", "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// StartReportScheduler 每分钟检查到期报表；生成 Markdown 摘要，可选 POST webhook。
func (s *Server) StartReportScheduler(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			due, err := s.st.DueReports(ctx, now.UTC())
			if err != nil {
				log.Printf("报表调度查询失败: %v", err)
				continue
			}
			for _, job := range due {
				report, err := s.buildReport(ctx)
				status := "ok"
				if err != nil {
					status = "error"
					report = "生成失败: " + err.Error()
				} else if job.Webhook != "" {
					if err := postWebhook(ctx, job.Webhook, job.Name, report); err != nil {
						status = "webhook_error"
						report += "\n\nwebhook 失败: " + err.Error()
					}
				}
				if err := s.st.FinishReport(ctx, job.ID, status, report); err != nil {
					log.Printf("报表任务 %d 状态写入失败: %v", job.ID, err)
				}
			}
		}
	}
}

func (s *Server) buildReport(ctx context.Context) (string, error) {
	now := time.Now().UTC()
	from := now.Add(-24 * time.Hour)
	top, err := s.st.Top(ctx, store.TopQuery{Dim: "app", Metric: "bytes", From: from, To: now, Limit: 10})
	if err != nil {
		return "", err
	}
	exp, err := s.st.Experience(ctx, store.ExperienceFilter{From: from, To: now, Dim: "app", Limit: 10})
	if err != nil {
		return "", err
	}
	tr, err := s.st.TrafficIntel(ctx, store.TrafficIntelFilter{From: from, To: now, Limit: 10})
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# applog 日报 %s\n\n", now.Format("2006-01-02 15:04 UTC"))
	fmt.Fprintf(&b, "- 窗口：%s ~ %s\n", from.Format(time.RFC3339), now.Format(time.RFC3339))
	fmt.Fprintf(&b, "- 流量：%d 应用，Top 应用：", len(top.Rows))
	if len(top.Rows) > 0 {
		fmt.Fprintf(&b, "%s（%d bytes）", top.Rows[0].Label, top.Rows[0].BytesTotal)
	}
	fmt.Fprintf(&b, "\n- 体验：RTT p95 %.1f ms，重传率 %.2f%%\n", float64(exp.RTTP95)/1000, exp.RetransRate*100)
	fmt.Fprintf(&b, "- 策略命中：%d 次，涉及 %d 台设备，dryrun %d 次\n\n", tr.Total, tr.Devices, tr.DryRun)
	b.WriteString("## Top 应用\n\n")
	for _, row := range top.Rows {
		fmt.Fprintf(&b, "- %s: %d bytes / %d 流\n", row.Label, row.BytesTotal, row.Flows)
	}
	b.WriteString("\n## 体验\n\n")
	for _, row := range exp.Rows {
		if row.RTTP95 > 0 {
			fmt.Fprintf(&b, "- %s: RTT p95 %.0f ms，重传 %.2f%%，%d 流\n", row.Label, float64(row.RTTP95)/1000, row.RetransRate*100, row.Flows)
		}
	}
	return b.String(), nil
}

func postWebhook(ctx context.Context, url, name, report string) error {
	payload, _ := json.Marshal(map[string]any{
		"name": name, "generated_at": time.Now().UTC(), "markdown": report,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("webhook HTTP %d", resp.StatusCode)
	}
	return nil
}
