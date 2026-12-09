package store

import (
	"context"
	"fmt"
	"time"
)

// TrafficJoinFilter 是策略事件与 flow 关联覆盖的查询条件。
type TrafficJoinFilter struct {
	From, To time.Time
	Sender   string
}

type TrafficJoinRow struct {
	PolicyID int    `json:"policy_id"`
	Action   string `json:"action"`
	Flows    int64  `json:"flows"`
	Matched  int64  `json:"matched"`
}

// TrafficJoin 统计 v2 traffic 的 flow_id 覆盖，不代表策略命中一定伴随一条 flow：
// flow 采样/最小字节过滤会天然造成缺口。
type TrafficJoin struct {
	From      time.Time        `json:"from"`
	To        time.Time        `json:"to"`
	Total     int64            `json:"total"`
	WithID    int64            `json:"with_flow_id"`
	Matched   int64            `json:"matched"`
	Unmatched int64            `json:"unmatched"`
	Coverage  float64          `json:"coverage"`
	Rows      []TrafficJoinRow `json:"rows"`
}

func (s *Store) TrafficJoin(ctx context.Context, f TrafficJoinFilter) (TrafficJoin, error) {
	out := TrafficJoin{From: f.From, To: f.To, Rows: []TrafficJoinRow{}}
	args := []any{f.From, f.To}
	where := "t.ts>=$1 AND t.ts<$2"
	if f.Sender != "" {
		args = append(args, f.Sender)
		where += fmt.Sprintf(" AND t.sender=$%d", len(args))
	}
	err := s.pool.QueryRow(ctx, `SELECT count(*),
			count(*) FILTER (WHERE t.flow_id IS NOT NULL AND t.flow_id<>''),
			count(*) FILTER (WHERE EXISTS (
				SELECT 1 FROM flow_events f
				WHERE f.sender=t.sender AND f.flow_id=t.flow_id AND t.flow_id<>''
				  AND f.ts>=t.ts-interval '10 minutes' AND f.ts<t.ts+interval '10 minutes'
			))
		FROM traffic_events t WHERE `+where, args...).Scan(&out.Total, &out.WithID, &out.Matched)
	if err != nil {
		return out, fmt.Errorf("策略/flow 覆盖: %w", err)
	}
	out.Unmatched = out.WithID - out.Matched
	if out.WithID > 0 {
		out.Coverage = float64(out.Matched) / float64(out.WithID)
	}
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`SELECT COALESCE(t.policy_id,0),
			COALESCE(NULLIF(t.action,''), CASE t.kind WHEN 'permit' THEN 'allow' WHEN 'ratelimit' THEN 'shape' ELSE 'deny' END),
			count(*),
			count(*) FILTER (WHERE EXISTS (
				SELECT 1 FROM flow_events f
				WHERE f.sender=t.sender AND f.flow_id=t.flow_id AND t.flow_id<>''
				  AND f.ts>=t.ts-interval '10 minutes' AND f.ts<t.ts+interval '10 minutes'
			))
		FROM traffic_events t WHERE %s AND t.flow_id IS NOT NULL AND t.flow_id<>''
		GROUP BY 1,2 ORDER BY 3 DESC, 1 LIMIT 50`, where), args...)
	if err != nil {
		return out, fmt.Errorf("策略/flow 明细: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var r TrafficJoinRow
		if err := rows.Scan(&r.PolicyID, &r.Action, &r.Flows, &r.Matched); err != nil {
			return out, err
		}
		out.Rows = append(out.Rows, r)
	}
	return out, rows.Err()
}
