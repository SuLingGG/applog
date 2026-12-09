package store

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// DomainIntelRow 是域名在当前窗口与上一等长窗口的对比；Linked/Answers 是
// DNS 应答后 5 分钟内、同一设备出现对应 peer 连接的比例（粗略关联）。
type DomainIntelRow struct {
	QName       string  `json:"qname"`
	Hits        int64   `json:"hits"`
	PrevHits    int64   `json:"prev_hits"`
	Delta       int64   `json:"delta"`
	Change      float64 `json:"change"`
	Devices     int64   `json:"devices"`
	PrevDevices int64   `json:"prev_devices"`
	NXDomain    int64   `json:"nxdomain"`
	OK          int64   `json:"ok"`
	Answers     int64   `json:"answers"`
	Linked      int64   `json:"linked"`
}

type DomainIntel struct {
	From     time.Time        `json:"from"`
	To       time.Time        `json:"to"`
	PrevFrom time.Time        `json:"prev_from"`
	Rows     []DomainIntelRow `json:"rows"`
}

type DomainIntelFilter struct {
	From, To time.Time
	Sender   string
	Limit    int
}

func (s *Store) DomainIntel(ctx context.Context, f DomainIntelFilter) (DomainIntel, error) {
	out := DomainIntel{From: f.From, To: f.To, PrevFrom: f.From.Add(-f.To.Sub(f.From)), Rows: []DomainIntelRow{}}
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 50
	}
	checkArgs := []any{f.From, f.To}
	checkSender := ""
	if f.Sender != "" {
		checkArgs = append(checkArgs, f.Sender)
		checkSender = fmt.Sprintf(" AND sender=$%d", len(checkArgs))
	}
	var newQueries int64
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM dns_events
		WHERE ts>=$1 AND ts<$2 AND direction='query'`+checkSender, checkArgs...).Scan(&newQueries)

	hitCond := "direction='query'"
	responseCond := "direction='response'"
	if newQueries == 0 {
		// 旧数据没有 direction，按旧契约 response 兼容；一旦新 query 出现，旧行不再混入。
		hitCond = "direction IS NULL"
		responseCond = "direction IS NULL"
	}

	args := []any{out.PrevFrom, f.From, f.To}
	senderCond := ""
	if f.Sender != "" {
		args = append(args, f.Sender)
		senderCond = fmt.Sprintf(" AND sender=$%d", len(args))
	}
	args = append(args, f.Limit)
	sql := fmt.Sprintf(`WITH cur AS (
			SELECT qname,
				count(*) FILTER (WHERE `+hitCond+`) hits,
				count(DISTINCT dev) FILTER (WHERE `+hitCond+`) devs,
				count(*) FILTER (WHERE `+responseCond+`
					AND (status='nxdomain' OR (status IS NULL AND rcode=3))) nx,
				count(*) FILTER (WHERE `+responseCond+`
					AND (status='ok' OR (status IS NULL AND rcode=0))) ok
			FROM dns_events WHERE ts>=$2 AND ts<$3%s GROUP BY qname
		), prev AS (
			SELECT qname,
				count(*) FILTER (WHERE `+hitCond+`) hits,
				count(DISTINCT dev) FILTER (WHERE `+hitCond+`) devs
			FROM dns_events WHERE ts>=$1 AND ts<$2%s GROUP BY qname
		), merged AS (
			SELECT COALESCE(c.qname,p.qname) qname,
				COALESCE(c.hits,0) hits, COALESCE(p.hits,0) prev_hits,
				COALESCE(c.devs,0) devs, COALESCE(p.devs,0) prev_devs,
				COALESCE(c.nx,0) nx, COALESCE(c.ok,0) ok
			FROM cur c FULL JOIN prev p USING (qname)
		)
		SELECT qname, hits, prev_hits, devs, prev_devs, nx, ok
		FROM merged ORDER BY GREATEST(hits, prev_hits) DESC, qname LIMIT $%d`,
		senderCond, senderCond, len(args))
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return out, fmt.Errorf("域名情报: %w", err)
	}
	defer rows.Close()
	names := []string{}
	byName := map[string]int{}
	for rows.Next() {
		var r DomainIntelRow
		if err := rows.Scan(&r.QName, &r.Hits, &r.PrevHits, &r.Devices, &r.PrevDevices, &r.NXDomain, &r.OK); err != nil {
			return out, err
		}
		r.Delta = r.Hits - r.PrevHits
		if r.PrevHits > 0 {
			r.Change = float64(r.Delta) / float64(r.PrevHits)
		}
		byName[r.QName] = len(out.Rows)
		out.Rows = append(out.Rows, r)
		names = append(names, r.QName)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	if len(names) == 0 {
		return out, nil
	}
	args = []any{f.From, f.To, names}
	if f.Sender != "" {
		args = append(args, f.Sender)
	}
	linkSQL := `SELECT d.qname, count(*) answers,
			count(*) FILTER (WHERE EXISTS (
				SELECT 1 FROM flow_events f
				WHERE f.dev=d.dev AND f.peer=d.a AND d.a<>''
				  AND f.ts>=d.ts AND f.ts<d.ts+interval '5 minutes'
			)) linked
		FROM dns_events d
		WHERE d.ts>=$1 AND d.ts<$2 AND d.qname=ANY($3)
		  AND ` + strings.ReplaceAll(responseCond, "direction", "d.direction") + `
		  AND (d.status IS NULL OR d.status<>'timeout')` +
		func() string {
			if f.Sender != "" {
				return " AND d.sender=$4"
			}
			return ""
		}() + ` GROUP BY d.qname`
	lrows, err := s.pool.Query(ctx, linkSQL, args...)
	if err != nil {
		return out, fmt.Errorf("域名关联: %w", err)
	}
	defer lrows.Close()
	for lrows.Next() {
		var name string
		var answers, linked int64
		if err := lrows.Scan(&name, &answers, &linked); err != nil {
			return out, err
		}
		if i, ok := byName[name]; ok {
			out.Rows[i].Answers = answers
			out.Rows[i].Linked = linked
		}
	}
	return out, lrows.Err()
}
