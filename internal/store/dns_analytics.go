package store

import (
	"context"
	"fmt"
	"time"
)

// DNSAnalyticsFilter 是 DNS 健康与重复解析分析的公共窗口过滤条件。
type DNSAnalyticsFilter struct {
	From, To time.Time
	Sender   string
	Limit    int
}

// DNSBucketRow 是按 qtype/rcode 聚合的计数行。
type DNSBucketRow struct {
	Key  string `json:"key"`
	Hits int64  `json:"hits"`
}

// DNSUPstreamRow 是 DNS 服务器（peer）的查询与失败分布。
type DNSUPstreamRow struct {
	Peer     string `json:"peer"`
	Hits     int64  `json:"hits"`
	NXDomain int64  `json:"nxdomain"`
	Other    int64  `json:"other"`
	Country  string `json:"country,omitempty"`
	Province string `json:"province,omitempty"`
	City     string `json:"city,omitempty"`
	District string `json:"district,omitempty"`
	ISP      string `json:"isp,omitempty"`
}

// DNSFailureRow 是按域名聚合的失败分布。
type DNSFailureRow struct {
	QName    string `json:"qname"`
	Hits     int64  `json:"hits"`
	Fails    int64  `json:"fails"`
	NXDomain int64  `json:"nxdomain"`
	Devices  int64  `json:"devices"`
}

// DNSHealth 是 DNS 查询健康总览。rcode=4（NOTIMP）归入 Other，
// 不用“失败”掩盖具体应答码。
type DNSHealth struct {
	From         time.Time        `json:"from"`
	To           time.Time        `json:"to"`
	Total        int64            `json:"total"`
	UniqueQName  int64            `json:"unique_qnames"`
	Devices      int64            `json:"devices"`
	Upstreams    int64            `json:"upstreams"`
	NoError      int64            `json:"noerror"`
	NXDomain     int64            `json:"nxdomain"`
	ServFail     int64            `json:"servfail"`
	Refused      int64            `json:"refused"`
	Other        int64            `json:"other"`
	Trunc        int64            `json:"trunc"`
	ANY          int64            `json:"any"`
	QTypeRows    []DNSBucketRow   `json:"qtype_rows"`
	RCodeRows    []DNSBucketRow   `json:"rcode_rows"`
	UpstreamRows []DNSUPstreamRow `json:"upstream_rows"`
	FailureRows  []DNSFailureRow  `json:"failure_rows"`
}

func (f *DNSAnalyticsFilter) normalize() {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 10
	}
}

func dnsWindow(filter DNSAnalyticsFilter) (string, []any) {
	args := []any{filter.From, filter.To}
	sender := ""
	if filter.Sender != "" {
		args = append(args, filter.Sender)
		sender = fmt.Sprintf(" AND sender=$%d", len(args))
	}
	return sender, args
}

// DNSHealth 汇总窗口内 DNS 的查询量、应答码、类型、上游与失败域名。
func (s *Store) DNSHealth(ctx context.Context, f DNSAnalyticsFilter) (DNSHealth, error) {
	f.normalize()
	out := DNSHealth{From: f.From, To: f.To, QTypeRows: []DNSBucketRow{}, RCodeRows: []DNSBucketRow{},
		UpstreamRows: []DNSUPstreamRow{}, FailureRows: []DNSFailureRow{}}
	sender, args := dnsWindow(f)
	where := "ts>=$1 AND ts<$2" + sender

	err := s.pool.QueryRow(ctx, `SELECT count(*), count(DISTINCT qname), count(DISTINCT dev), count(DISTINCT peer),
			count(*) FILTER (WHERE COALESCE(rcode,0)=0),
			count(*) FILTER (WHERE rcode=3),
			count(*) FILTER (WHERE rcode=2),
			count(*) FILTER (WHERE rcode=5),
			count(*) FILTER (WHERE COALESCE(rcode,0) NOT IN (0,2,3,5)),
			count(*) FILTER (WHERE COALESCE(trunc,0)=1),
			count(*) FILTER (WHERE qtype=255)
		FROM dns_events WHERE `+where, args...).Scan(
		&out.Total, &out.UniqueQName, &out.Devices, &out.Upstreams, &out.NoError,
		&out.NXDomain, &out.ServFail, &out.Refused, &out.Other, &out.Trunc, &out.ANY,
	)
	if err != nil {
		return out, fmt.Errorf("DNS 健康总览: %w", err)
	}

	qargs := append(append([]any{}, args...), f.Limit)
	limitPos := len(qargs)
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`SELECT COALESCE(qtype::text,''), count(*)
		FROM dns_events WHERE %s GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT $%d`, where, limitPos), qargs...)
	if err != nil {
		return out, fmt.Errorf("DNS 类型分布: %w", err)
	}
	for rows.Next() {
		var r DNSBucketRow
		if err := rows.Scan(&r.Key, &r.Hits); err != nil {
			rows.Close()
			return out, err
		}
		out.QTypeRows = append(out.QTypeRows, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return out, err
	}
	rows.Close()

	rows, err = s.pool.Query(ctx, fmt.Sprintf(`SELECT COALESCE(rcode::text,''), count(*)
		FROM dns_events WHERE %s GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT $%d`, where, limitPos), qargs...)
	if err != nil {
		return out, fmt.Errorf("DNS 应答码分布: %w", err)
	}
	for rows.Next() {
		var r DNSBucketRow
		if err := rows.Scan(&r.Key, &r.Hits); err != nil {
			rows.Close()
			return out, err
		}
		out.RCodeRows = append(out.RCodeRows, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return out, err
	}
	rows.Close()

	rows, err = s.pool.Query(ctx, fmt.Sprintf(`SELECT peer, count(*),
			count(*) FILTER (WHERE rcode=3),
			count(*) FILTER (WHERE COALESCE(rcode,0) NOT IN (0,2,3,5)),
			COALESCE(max(split_part(country, E'\t', 1)),''), COALESCE(max(province),''), COALESCE(max(city),''),
			COALESCE(max(district),''), COALESCE(max(isp),'')
		FROM dns_events WHERE %s GROUP BY peer ORDER BY 2 DESC, 1 LIMIT $%d`, where, limitPos), qargs...)
	if err != nil {
		return out, fmt.Errorf("DNS 上游分布: %w", err)
	}
	for rows.Next() {
		var r DNSUPstreamRow
		if err := rows.Scan(&r.Peer, &r.Hits, &r.NXDomain, &r.Other, &r.Country,
			&r.Province, &r.City, &r.District, &r.ISP); err != nil {
			rows.Close()
			return out, err
		}
		out.UpstreamRows = append(out.UpstreamRows, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return out, err
	}
	rows.Close()

	rows, err = s.pool.Query(ctx, fmt.Sprintf(`SELECT qname, count(*),
			count(*) FILTER (WHERE COALESCE(rcode,0)<>0),
			count(*) FILTER (WHERE rcode=3), count(DISTINCT dev)
		FROM dns_events WHERE %s
		GROUP BY qname HAVING count(*) FILTER (WHERE COALESCE(rcode,0)<>0)>0
		ORDER BY 3 DESC, 2 DESC, 1 LIMIT $%d`, where, limitPos), qargs...)
	if err != nil {
		return out, fmt.Errorf("DNS 失败域名: %w", err)
	}
	for rows.Next() {
		var r DNSFailureRow
		if err := rows.Scan(&r.QName, &r.Hits, &r.Fails, &r.NXDomain, &r.Devices); err != nil {
			rows.Close()
			return out, err
		}
		out.FailureRows = append(out.FailureRows, r)
	}
	return out, rows.Err()
}

// DNSRepeatRow 是 (dev,qname,qtype) 在窗口内的重复查询明细。
type DNSRepeatRow struct {
	Dev     string    `json:"dev"`
	QName   string    `json:"qname"`
	QType   int       `json:"qtype"`
	Hits    int64     `json:"hits"`
	Repeats int64     `json:"repeats"`
	First   time.Time `json:"first"`
	Last    time.Time `json:"last"`
}

// DNSRepeat 用同设备同域名同类型在 60s 内的再次查询估算“缓存未命中候选”。
// DNS 日志没有 cache_hit 字段，因此不把它称为缓存命中率。
type DNSRepeat struct {
	From          time.Time      `json:"from"`
	To            time.Time      `json:"to"`
	WindowSeconds int            `json:"window_seconds"`
	Queries       int64          `json:"queries"`
	RepeatQueries int64          `json:"repeat_queries"`
	Pairs         int64          `json:"pairs"`
	RepeatedPairs int64          `json:"repeated_pairs"`
	RepeatRate    float64        `json:"repeat_rate"`
	Rows          []DNSRepeatRow `json:"rows"`
}

// DNSRepeat 统计 DNS 查询中的重复解析压力。
func (s *Store) DNSRepeat(ctx context.Context, f DNSAnalyticsFilter) (DNSRepeat, error) {
	f.normalize()
	out := DNSRepeat{From: f.From, To: f.To, WindowSeconds: 60, Rows: []DNSRepeatRow{}}
	sender, args := dnsWindow(f)
	where := "ts>=$1 AND ts<$2" + sender
	cte := `WITH q AS (
		SELECT dev, qname, COALESCE(qtype,0) AS qtype, ts,
			lag(ts) OVER (PARTITION BY dev, qname, COALESCE(qtype,0) ORDER BY ts, id) AS prev_ts
		FROM dns_events WHERE ` + where + `
	)`
	err := s.pool.QueryRow(ctx, cte+` SELECT count(*),
			count(*) FILTER (WHERE prev_ts IS NOT NULL AND ts-prev_ts <= interval '60 seconds'),
			count(DISTINCT (dev,qname,qtype)),
			count(DISTINCT (dev,qname,qtype)) FILTER (WHERE prev_ts IS NOT NULL AND ts-prev_ts <= interval '60 seconds')
		FROM q`, args...).Scan(&out.Queries, &out.RepeatQueries, &out.Pairs, &out.RepeatedPairs)
	if err != nil {
		return out, fmt.Errorf("DNS 重复查询总览: %w", err)
	}
	if out.Queries > 0 {
		out.RepeatRate = float64(out.RepeatQueries) / float64(out.Queries)
	}

	rargs := append(append([]any{}, args...), f.Limit)
	rows, err := s.pool.Query(ctx, cte+fmt.Sprintf(` SELECT dev, qname, qtype, count(*),
			count(*) FILTER (WHERE prev_ts IS NOT NULL AND ts-prev_ts <= interval '60 seconds'),
			min(ts), max(ts)
		FROM q GROUP BY 1,2,3 HAVING count(*)>1
		ORDER BY 5 DESC, 4 DESC, 2 LIMIT $%d`, len(rargs)), rargs...)
	if err != nil {
		return out, fmt.Errorf("DNS 重复查询明细: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var r DNSRepeatRow
		if err := rows.Scan(&r.Dev, &r.QName, &r.QType, &r.Hits, &r.Repeats, &r.First, &r.Last); err != nil {
			return out, err
		}
		out.Rows = append(out.Rows, r)
	}
	return out, rows.Err()
}
