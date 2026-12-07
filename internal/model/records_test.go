package model

import (
	"os"
	"path/filepath"
	"testing"
)

// 用 appdpi 的真实 NDJSON 样例验证解析：契约字段不能漂。
func TestParseRealFixture(t *testing.T) {
	dir := filepath.Join("..", "..", "tests", "fixtures", "real")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读取 fixture: %v", err)
	}
	total := 0
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".jsonl" {
			continue
		}
		lines := readLines(t, filepath.Join(dir, e.Name()))
		for _, line := range lines {
			rec, err := ParseLine(line)
			if err != nil {
				t.Fatalf("%s 解析失败: %v\n%s", e.Name(), err, line)
			}
			if rec.Sender != "a1d23ca8e06b" {
				t.Fatalf("sender 解析错误: %q", rec.Sender)
			}
			if rec.Boot != 1796682553000 {
				t.Fatalf("boot 解析错误: %d", rec.Boot)
			}
			switch rec.Kind {
			case TypeMeta:
				if rec.Meta.Schema != 2 {
					t.Fatalf("meta.schema=%d", rec.Meta.Schema)
				}
				if rec.Meta.Sampling == nil || Deref(rec.Meta.Sampling.Flow) != 1 {
					t.Fatalf("meta.sampling 解析错误")
				}
				if len(rec.Meta.CapabilitiesByType["flow"]) == 0 {
					t.Fatalf("capabilities_by_type.flow 为空")
				}
			case TypeFlow:
				f := rec.Flow
				if f.BytesTotal == nil {
					t.Fatalf("flow bytes_total 缺失")
				}
				if got := Deref(f.BytesC2S) + Deref(f.BytesS2C); got != *f.BytesTotal {
					t.Fatalf("flow bytes_total=%d 与 c2s+s2c=%d 不一致", *f.BytesTotal, got)
				}
				if f.EndTS == nil || f.TCPState == nil {
					t.Fatalf("flow v2 字段缺失")
				}
			case TypeIP:
				if rec.IP.InBytes == nil {
					t.Fatalf("ip in_bytes 缺失")
				}
				// 契约里没有的字段不能凭空出现。
				if rec.IP.Mac != "" {
					t.Fatalf("mac 应为空，实际 %q", rec.IP.Mac)
				}
			}
			total++
		}
	}
	if total < 15 {
		t.Fatalf("fixture 记录太少: %d", total)
	}
}

func TestParseRejects(t *testing.T) {
	cases := []string{
		``,
		`{`,
		`{"v":1,"t":"nope","seq":1,"ts":1730000000,"sender":"x","boot":1}`,
		`{"v":2,"t":"ip","seq":1,"ts":1730000000,"sender":"x","boot":1}`,
		`{"v":1,"t":"ip","seq":1,"ts":1730000000,"boot":1}`,
		`{"v":1,"t":"ip","seq":1,"ts":1730000000,"sender":"x"}`,
		`{"v":1,"t":"flow","seq":1,"ts":1730000000,"sender":"x","boot":1}`,
	}
	for _, c := range cases {
		if _, err := ParseLine([]byte(c)); err == nil {
			t.Fatalf("应拒绝: %s", c)
		}
	}
}

// 缺失字段与 0 必须能区分：JSON 里没有 in_bytes 时指针为 nil。
func TestMissingIsNotZero(t *testing.T) {
	line := `{"v":1,"t":"ip","seq":2,"ts":1730000000,"sender":"x","boot":1,"dev":"192.0.2.1","in_bytes":0}`
	rec, err := ParseLine([]byte(line))
	if err != nil {
		t.Fatal(err)
	}
	if rec.IP.InBytes == nil || *rec.IP.InBytes != 0 {
		t.Fatalf("in_bytes=0 应保留为指针 0")
	}
	if rec.IP.OutBytes != nil {
		t.Fatalf("缺失的 out_bytes 应为 nil")
	}
}

func readLines(t *testing.T, path string) [][]byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out [][]byte
	start := 0
	for i, c := range b {
		if c == '\n' {
			if i > start {
				out = append(out, b[start:i])
			}
			start = i + 1
		}
	}
	if start < len(b) {
		out = append(out, b[start:])
	}
	return out
}
