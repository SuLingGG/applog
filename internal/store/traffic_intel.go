package store

import (
	"context"
	"fmt"
	"time"
)

type TrafficPolicyRow struct {
	PolicyID int64     `json:"policy_id"`
	Kind     string    `json:"kind"`
	Mode     string    `json:"mode"`
	App      string    `json:"app,omitempty"`
	Hits     int64     `json:"hits"`
	Devices  int64     `json:"devices"`
	Dsts     int64     `json:"dsts"`
	First    time.Time `json:"first"`
	Last     time.Time `json:"last"`
}

type TrafficDeviceRow struct {
	Dev      string    `json:"dev"`
	Hits     int64     `json:"hits"`
	Policies int64     `json:"policies"`
	Dsts     int64     `json:"dsts"`
	First    time.Time `json:"first"`
	Last     time.Time `json:"last"`
}

type TrafficIntel struct {
	From         time.Time          `json:"from"`
	To           time.Time          `json:"to"`
	Total        int64              `json:"total"`
	Devices      int64              `json:"devices"`
	Policies     int64              `json:"policies"`
	DryRun       int64              `json:"dryrun"`
	PoliciesRows []TrafficPolicyRow `json:"policy_rows"`
	DeviceRows   []TrafficDeviceRow `json:"device_rows"`
}

type TrafficIntelFilter struct {
	From, To time.Time
	Sender   string
	Limit    int
}

func (s *Store) TrafficIntel(ctx context.Context, f TrafficIntelFilter) (TrafficIntel, error) {
	out := TrafficIntel{From: f.From, To: f.To, PoliciesRows: []TrafficPolicyRow{}, DeviceRows: []TrafficDeviceRow{}}
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 50
	}
	args := []any{f.From, f.To}
	where := "ts>=$1 AND ts<$2"
	if f.Sender != "" {
		args = append(args, f.Sender)
		where += fmt.Sprintf(" AND sender=$%d", len(args))
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*), count(DISTINCT dev),
			count(DISTINCT COALESCE(policy_id,0)), count(*) FILTER (WHERE mode='dryrun')
		FROM traffic_events WHERE `+where, args...).
		Scan(&out.Total, &out.Devices, &out.Policies, &out.DryRun); err != nil {
		return out, err
	}

	pArgs := append(append([]any{}, args...), f.Limit)
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`SELECT COALESCE(policy_id,0), COALESCE(kind,''),
			COALESCE(mode,''), COALESCE(max(appcname), max(appname), ''),
			count(*), count(DISTINCT dev), count(DISTINCT dst), min(ts), max(ts)
		FROM traffic_events WHERE %s
		GROUP BY 1,2,3 ORDER BY count(*) DESC LIMIT $%d`, where, len(pArgs)), pArgs...)
	if err != nil {
		return out, fmt.Errorf("策略命中聚合: %w", err)
	}
	for rows.Next() {
		var r TrafficPolicyRow
		if err := rows.Scan(&r.PolicyID, &r.Kind, &r.Mode, &r.App, &r.Hits, &r.Devices,
			&r.Dsts, &r.First, &r.Last); err != nil {
			rows.Close()
			return out, err
		}
		out.PoliciesRows = append(out.PoliciesRows, r)
	}
	rows.Close()

	dArgs := append(append([]any{}, args...), f.Limit)
	drows, err := s.pool.Query(ctx, fmt.Sprintf(`SELECT dev, count(*), count(DISTINCT COALESCE(policy_id,0)),
			count(DISTINCT dst), min(ts), max(ts)
		FROM traffic_events WHERE %s GROUP BY dev ORDER BY count(*) DESC LIMIT $%d`, where, len(dArgs)), dArgs...)
	if err != nil {
		return out, fmt.Errorf("设备命中聚合: %w", err)
	}
	defer drows.Close()
	for drows.Next() {
		var r TrafficDeviceRow
		if err := drows.Scan(&r.Dev, &r.Hits, &r.Policies, &r.Dsts, &r.First, &r.Last); err != nil {
			return out, err
		}
		out.DeviceRows = append(out.DeviceRows, r)
	}
	return out, drows.Err()
}
