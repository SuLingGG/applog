package store

import (
	"context"
	"testing"
)

func TestIntegrationAuditAndStorage(t *testing.T) {
	st := testStore(t)
	defer st.Close()
	ctx := context.Background()
	if err := st.AddAudit(ctx, AuditEntry{Username: "admin", Action: "login", Target: "auth", IP: "127.0.0.1", Result: "ok"}); err != nil {
		t.Fatal(err)
	}
	rows, err := st.ListAudit(ctx, "login", 10)
	if err != nil || len(rows) != 1 || rows[0].Username != "admin" {
		t.Fatalf("审计列表异常: %+v %v", rows, err)
	}
	spans, err := st.TableSpans(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(spans) == 0 {
		t.Fatal("分区范围为空")
	}
}
