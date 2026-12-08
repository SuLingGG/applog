package store

import (
	"context"
	"testing"
	"time"

	"github.com/suling/applog/internal/model"
)

func TestIntegrationDeviceAssets(t *testing.T) {
	st := testStore(t)
	defer st.Close()
	ctx := context.Background()
	host := "nas-01"
	mac := "aa:bb:cc:dd:ee:ff"
	bridge := "br-lan"
	vlan := 20
	live := 1
	conns := int64(7)
	rec := func(seq int64, ts int64, in int64) *model.Record {
		env := model.Envelope{V: 1, T: "ip", Seq: seq, TS: ts, Sender: "s1", Boot: 1700000000000}
		return &model.Record{Envelope: env, Kind: model.TypeIP, IP: &model.IP{
			Envelope: env,
			Dev:      "10.1.2.3", Hostname: host, Mac: mac, Bridge: bridge,
			Vlan: &vlan, Live: &live, Conns: &conns, InBytes: &in, OutBytes: &in,
		}}
	}
	if _, err := st.Ingest(ctx, []*model.Record{rec(1, fixtureReceived.Unix(), 100)}, nil, BatchMeta{ReceivedAt: fixtureReceived}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Ingest(ctx, []*model.Record{rec(2, fixtureReceived.Add(time.Minute).Unix(), 300)}, nil, BatchMeta{ReceivedAt: fixtureReceived.Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	rows, err := st.Assets(ctx, "", "nas", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("资产行数=%d，期望 1", len(rows))
	}
	a := rows[0]
	if a.Hostname != host || a.Mac != mac || a.Bridge != bridge || a.VLAN == nil || *a.VLAN != vlan {
		t.Fatalf("资产字段未落库: %+v", a)
	}
	if a.InBytes == nil || *a.InBytes != 300 {
		t.Fatalf("资产应取最新累计值: %+v", a)
	}
}
