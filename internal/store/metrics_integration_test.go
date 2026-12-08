package store

import (
	"context"
	"testing"
	"time"
)

func TestIntegrationMetricsAndRetention(t *testing.T) {
	st := testStore(t)
	defer st.Close()
	ctx := context.Background()
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	old := now.AddDate(0, 0, -40)
	if err := st.EnsurePartitions(ctx, old, old); err != nil {
		t.Fatal(err)
	}
	dropped, err := st.DropOldPartitions(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	foundOldFlow := false
	for _, name := range dropped {
		if name == partitionName("flow_events", old) {
			foundOldFlow = true
		}
		if name == partitionName("snapshots_1m", old) {
			t.Fatalf("快照保留 365 天，不应被删除: %s", name)
		}
	}
	if !foundOldFlow {
		t.Fatalf("40 天前的 flow 分区应被删除，实际 %v", dropped)
	}
	m, err := st.Metrics(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if m.DBSizeBytes <= 0 || m.Partitions == nil {
		t.Fatalf("metrics 异常: %+v", m)
	}
}
