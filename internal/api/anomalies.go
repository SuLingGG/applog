package api

import (
	"net/http"
	"sort"

	"github.com/suling/applog/internal/store"
)

type anomalyItem struct {
	Kind          string  `json:"kind"`
	Severity      string  `json:"severity"`
	Entity        string  `json:"entity"`
	Metric        string  `json:"metric"`
	Value         float64 `json:"value"`
	Denominator   int64   `json:"denominator,omitempty"`
	WindowSeconds int     `json:"window_seconds,omitempty"`
	Detail        string  `json:"detail"`
}

// handleAnomalies 汇总体验/行为/域名/DNS/会话/策略关联的启发式异常；不做持久化告警状态。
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
		if row.Flows >= 500 && row.RTTMissing*100 >= row.Flows*80 {
			items = append(items, anomalyItem{Kind: "qoe_missing", Severity: "info", Entity: row.Label,
				Metric: "rtt_missing_rate", Value: float64(row.RTTMissing) / float64(row.Flows),
				Denominator: row.Flows, WindowSeconds: 3600,
				Detail: "超过一半的 TCP 流没有 RTT 样本，先检查采集覆盖率"})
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
	// DNS：超时/慢解析/NXDOMAIN 集中；timeout 的 3000ms 不进入延迟分位。
	dns, err := s.st.DNSHealth(r.Context(), store.DNSAnalyticsFilter{From: from, To: to, Sender: sender, Limit: 20})
	if err == nil {
		if dns.Queries >= 100 && dns.Timeouts*100 >= dns.Queries*5 {
			items = append(items, anomalyItem{Kind: "dns_timeout", Severity: "warn", Entity: "DNS",
				Metric: "timeout_rate", Value: float64(dns.Timeouts) / float64(dns.Queries),
				Denominator: dns.Queries, WindowSeconds: 3600,
				Detail: "DNS 超时率超过 5%，按查询数计算"})
		}
		if dns.P95MS >= 1000 && dns.SlowCount > 0 {
			items = append(items, anomalyItem{Kind: "dns_slow", Severity: "warn", Entity: "DNS",
				Metric: "p95_ms", Value: dns.P95MS, Denominator: dns.Responses, WindowSeconds: 3600,
				Detail: "DNS p95 延迟超过 1000ms（已排除 timeout 合成值）"})
		}
		for _, row := range dns.UpstreamRows {
			if row.Responses >= 50 && row.Timeouts*100 >= row.Responses*10 {
				items = append(items, anomalyItem{Kind: "dns_upstream_timeout", Severity: "warn", Entity: row.Peer,
					Metric: "timeout_rate", Value: float64(row.Timeouts) / float64(row.Responses),
					Denominator: row.Responses, WindowSeconds: 3600,
					Detail: "该 DNS 服务器超时率超过 10%"})
			}
			if row.Responses >= 100 && row.NXDomain*100 >= row.Responses*30 {
				items = append(items, anomalyItem{Kind: "dns_upstream_nx", Severity: "info", Entity: row.Peer,
					Metric: "nxdomain_rate", Value: float64(row.NXDomain) / float64(row.Responses),
					Denominator: row.Responses, WindowSeconds: 3600,
					Detail: "该 DNS 服务器 NXDOMAIN 比例超过 30%"})
			}
		}
	}

	if dns.Queries > 0 && dns.LegacyRows > 0 {
		items = append(items, anomalyItem{Kind: "dns_legacy_mixed", Severity: "info", Entity: "DNS",
			Metric: "legacy_rows", Value: float64(dns.LegacyRows), Denominator: dns.Queries, WindowSeconds: 3600,
			Detail: "窗口内混有旧 direction=NULL 行，新 query/response 比率已排除旧行"})
	}
	if dns.Queries >= 100 && dns.PairingRate < 0.9 {
		items = append(items, anomalyItem{Kind: "dns_pairing", Severity: "info", Entity: "DNS",
			Metric: "pairing_rate", Value: dns.PairingRate, Denominator: dns.Queries, WindowSeconds: 3600,
			Detail: "DNS query/response 配对率低于 90%，需排查 pending 容量或窗口边界"})
	}
	if dns.Responses >= 100 && dns.NoErrorRate < 0.8 {
		items = append(items, anomalyItem{Kind: "dns_failure", Severity: "warn", Entity: "DNS",
			Metric: "noerror_rate", Value: dns.NoErrorRate, Denominator: dns.Responses, WindowSeconds: 3600,
			Detail: "DNS NOERROR 率低于 80%（不包含 timeout）"})
	}
	clients, err := s.st.DNSClientBehavior(r.Context(), from, to, sender, 20)
	if err == nil {
		for _, c := range clients {
			if c.Queries >= 100 && c.UniqueNames >= 200 {
				items = append(items, anomalyItem{Kind: "dns_client_fanout", Severity: "info", Entity: c.Dev,
					Metric: "unique_qnames", Value: float64(c.UniqueNames), Denominator: c.Queries, WindowSeconds: 3600,
					Detail: "该设备 DNS 唯一域名数较高，仅作扇出候选，不定性恶意"})
			}
		}
	}
	rate, err := s.st.RateValidity(r.Context(), from, to, sender)
	if err == nil && rate.Total >= 100 && float64(rate.Valid1s)/float64(rate.Total) < 0.05 {
		items = append(items, anomalyItem{Kind: "rate_validity", Severity: "info", Entity: "ip",
			Metric: "rate_1s_valid_rate", Value: float64(rate.Valid1s) / float64(rate.Total),
			Denominator: rate.Total, WindowSeconds: 3600,
			Detail: "1s 速率有效样本不足 5%，不能据此做微突发结论"})
	}

	idc, err := s.st.Identification(r.Context(), store.IdentificationFilter{From: from, To: to, Sender: sender, Limit: 1})
	if err == nil && idc.ModernFlows >= 1000 && idc.AppRate < 0.5 {
		items = append(items, anomalyItem{Kind: "identification_coverage", Severity: "info", Entity: "flow",
			Metric: "app_rate", Value: idc.AppRate, Denominator: idc.ModernFlows, WindowSeconds: 3600,
			Detail: "有 source 字段的 flow 中应用识别率低于 50%，先检查识别通道/未知流量去向"})
	}

	structure, err := s.st.SessionStructure(r.Context(), store.SessionStructureFilter{From: from, To: to, Sender: sender, Limit: 20})
	if err == nil && structure.CloseKnown >= 50 {
		rstRate := float64(structure.RSTFlows) / float64(structure.CloseKnown)
		if rstRate > 0.1 {
			items = append(items, anomalyItem{Kind: "tcp_rst", Severity: "warn", Entity: "TCP",
				Metric: "rst_rate", Value: rstRate, Denominator: structure.CloseKnown, WindowSeconds: 3600,
				Detail: "RST 占已观测 close_reason 的 TCP 流超过 10%；RST 不等于策略阻断"})
		}
	}

	// 策略 ↔ flow：只有存在 v2 flow_id 时才判断；覆盖率天然受 flow 采样/过滤影响。
	if tj, err := s.st.TrafficJoin(r.Context(), store.TrafficJoinFilter{From: from, To: to, Sender: sender}); err == nil && tj.WithID >= 100 {
		if tj.Coverage < 0.8 {
			items = append(items, anomalyItem{Kind: "traffic_flow_join", Severity: "info", Entity: "策略",
				Metric: "join_coverage", Value: tj.Coverage, Denominator: tj.WithID, WindowSeconds: 3600,
				Detail: "策略 flow_id 与 flow 的匹配覆盖率低于 80%，需排除采样/最小字节过滤"})
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		order := map[string]int{"critical": 0, "warn": 1, "info": 2}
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
