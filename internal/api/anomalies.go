package api

import (
	"net/http"
	"sort"

	"github.com/suling/applog/internal/store"
)

type anomalyItem struct {
	Kind     string  `json:"kind"`
	Severity string  `json:"severity"`
	Entity   string  `json:"entity"`
	Metric   string  `json:"metric"`
	Value    float64 `json:"value"`
	Detail   string  `json:"detail"`
}

// handleAnomalies 汇总体验/行为/域名三类启发式异常；不做持久化告警状态。
func (s *Server) handleAnomalies(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseRange(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	sender := qstr(r, "sender")
	items := []anomalyItem{}

	exp, err := s.st.Experience(r.Context(), store.ExperienceFilter{From: from, To: to, Sender: sender, Dim: "app", Limit: 100})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "体验异常查询失败")
		return
	}
	rates := make([]float64, 0, len(exp.Rows))
	rtts := make([]float64, 0, len(exp.Rows))
	for _, row := range exp.Rows {
		if row.Flows >= 10 {
			rates = append(rates, row.RetransRate)
			if row.RTTP95 > 0 {
				rtts = append(rtts, float64(row.RTTP95))
			}
		}
	}
	rateBase, rttBase := medianFloat(rates), medianFloat(rtts)
	for _, row := range exp.Rows {
		if row.Flows < 10 {
			continue
		}
		if row.RetransRate > 0.02 && row.RetransRate > rateBase*2 {
			items = append(items, anomalyItem{Kind: "retrans", Severity: "warn", Entity: row.Label,
				Metric: "retrans_rate", Value: row.RetransRate,
				Detail: "重传率高于 2% 且超过应用中位数 2 倍"})
		}
		if row.RTTP95 > 100000 && float64(row.RTTP95) > rttBase*2 {
			items = append(items, anomalyItem{Kind: "rtt", Severity: "warn", Entity: row.Label,
				Metric: "rtt_p95_us", Value: float64(row.RTTP95),
				Detail: "RTT p95 > 100ms 且超过应用中位数 2 倍"})
		}
	}

	beh, err := s.st.Behavior(r.Context(), store.BehaviorFilter{From: from, To: to, Sender: sender, Limit: 200})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "行为异常查询失败")
		return
	}
	for _, row := range beh.Rows {
		if row.FanoutAlert {
			items = append(items, anomalyItem{Kind: "fanout", Severity: "warn", Entity: row.Dev,
				Metric: "peers", Value: float64(row.Peers), Detail: "独立对端数异常高于设备中位数"})
		}
	}
	for _, c := range beh.ConflictIPs {
		items = append(items, anomalyItem{Kind: "mac_conflict", Severity: "info", Entity: c.Dev,
			Metric: "macs", Value: float64(c.MACs), Detail: "同一 IP 在窗口内出现多个 MAC"})
	}
	for _, c := range beh.ConflictMACs {
		items = append(items, anomalyItem{Kind: "ip_conflict", Severity: "info", Entity: c.Mac,
			Metric: "devs", Value: float64(c.Devs), Detail: "同一 MAC 在窗口内出现多个 IP"})
	}

	di, err := s.st.DomainIntel(r.Context(), store.DomainIntelFilter{From: from, To: to, Sender: sender, Limit: 100})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "域名异常查询失败")
		return
	}
	for _, row := range di.Rows {
		if row.Hits >= 10 && row.NXDomain*100 >= row.Hits*20 {
			items = append(items, anomalyItem{Kind: "nxdomain", Severity: "info", Entity: row.QName,
				Metric: "nxdomain_rate", Value: float64(row.NXDomain) / float64(row.Hits),
				Detail: "NXDOMAIN 比例超过 20%"})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		order := map[string]int{"warn": 1, "info": 2}
		if order[items[i].Severity] != order[items[j].Severity] {
			return order[items[i].Severity] < order[items[j].Severity]
		}
		return items[i].Kind < items[j].Kind
	})
	writeJSON(w, http.StatusOK, map[string]any{"from": from, "to": to, "items": items})
}

func medianFloat(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	cp := append([]float64{}, v...)
	sort.Float64s(cp)
	return cp[len(cp)/2]
}
