package store

import (
	"context"
	"testing"
)

func TestIntegrationExportJobs(t *testing.T) {
	st := testStore(t)
	defer st.Close()
	ctx := context.Background()
	job, err := st.CreateExportJob(ctx, "admin", "top", `{"dim":"app"}`)
	if err != nil {
		t.Fatal(err)
	}
	if job.ID == 0 || job.Status != "pending" {
		t.Fatalf("创建任务异常: %+v", job)
	}
	if err := st.StartExportJob(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.FinishExportJob(ctx, job.ID, "top.csv", "/tmp/top.csv", ""); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetExportJob(ctx, job.ID)
	if err != nil || got.Status != "done" || got.Filename != "top.csv" {
		t.Fatalf("任务完成态异常: %+v %v", got, err)
	}
	rows, err := st.ListExportJobs(ctx, 10)
	if err != nil || len(rows) != 1 {
		t.Fatalf("任务列表异常: %v %v", rows, err)
	}
}
