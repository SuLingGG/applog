package store

import (
	"context"
	"testing"
	"time"
)

func TestIntegrationSavedViewsAndReports(t *testing.T) {
	st := testStore(t)
	defer st.Close()
	ctx := context.Background()
	v, err := st.CreateSavedView(ctx, "admin", "应用 Top", "/top", `{"dim":"app"}`)
	if err != nil || v.ID == 0 {
		t.Fatalf("保存视图: %+v %v", v, err)
	}
	views, err := st.ListSavedViews(ctx, "admin")
	if err != nil || len(views) != 1 {
		t.Fatalf("视图列表: %v %v", views, err)
	}
	if err := st.DeleteSavedView(ctx, v.ID, "admin"); err != nil {
		t.Fatal(err)
	}

	r, err := st.CreateReport(ctx, "admin", "日报", "summary", "{}", 24, "")
	if err != nil || r.ID == 0 {
		t.Fatalf("报表任务: %+v %v", r, err)
	}
	due, err := st.DueReports(ctx, time.Now().UTC())
	if err != nil || len(due) != 1 {
		t.Fatalf("到期报表: %v %v", due, err)
	}
	if err := st.FinishReport(ctx, r.ID, "ok", "report"); err != nil {
		t.Fatal(err)
	}
	due, err = st.DueReports(ctx, time.Now().UTC())
	if err != nil || len(due) != 0 {
		t.Fatalf("完成后的报表不应再到期: %v %v", due, err)
	}
}
