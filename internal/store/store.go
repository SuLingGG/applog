// Package store 负责 PostgreSQL：迁移、分区、入库与查询。
package store

import (
	"context"
	"embed"

	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Store 是 PostgreSQL 访问层。
type Store struct {
	pool *pgxpool.Pool

	partMu sync.Mutex
	known  map[string]struct{}

	retentionFlowDays     int
	retentionSnapshotDays int
}

// Options 控制连接与保留期。
type Options struct {
	DSN                   string
	MaxConns              int32
	RetentionFlowDays     int
	RetentionSnapshotDays int
}

// Open 建立连接池并验证可用性。
func Open(ctx context.Context, opt Options) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(opt.DSN)
	if err != nil {
		return nil, fmt.Errorf("解析 DSN: %w", err)
	}
	if opt.MaxConns > 0 {
		cfg.MaxConns = opt.MaxConns
	}
	cfg.ConnConfig.RuntimeParams["application_name"] = "applog"
	cfg.ConnConfig.RuntimeParams["timezone"] = "UTC"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("连接 PostgreSQL: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("PostgreSQL ping: %w", err)
	}
	if opt.RetentionFlowDays <= 0 {
		opt.RetentionFlowDays = 30
	}
	if opt.RetentionSnapshotDays <= 0 {
		opt.RetentionSnapshotDays = 365
	}
	return &Store{
		pool:                  pool,
		known:                 make(map[string]struct{}),
		retentionFlowDays:     opt.RetentionFlowDays,
		retentionSnapshotDays: opt.RetentionSnapshotDays,
	}, nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

// Migrate 按文件名顺序执行未应用的迁移。每个迁移一个事务。
func (s *Store) Migrate(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version integer PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return fmt.Errorf("创建 schema_migrations: %w", err)
	}
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	for _, name := range files {
		ver, err := strconv.Atoi(strings.SplitN(name, "_", 2)[0])
		if err != nil {
			return fmt.Errorf("迁移文件名 %s 缺少版本号", name)
		}
		var exists bool
		if err := s.pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, ver).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		body, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("执行迁移 %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO schema_migrations(version) VALUES ($1)`, ver); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("记录迁移 %s: %w", name, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("提交迁移 %s: %w", name, err)
		}
	}
	return nil
}

// 分区表与保留策略。
var partitionedTables = []struct {
	name   string
	column string
}{
	{"flow_events", "ts"},
	{"dns_events", "ts"},
	{"traffic_events", "ts"},
	{"snapshots_1m", "ts"},
}

// EnsurePartitions 保证 [from, to] 覆盖的 UTC 天分区存在。
func (s *Store) EnsurePartitions(ctx context.Context, from, to time.Time) error {
	if from.After(to) {
		from, to = to, from
	}
	start := dayUTC(from)
	end := dayUTC(to)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		for _, t := range partitionedTables {
			name := partitionName(t.name, d)
			s.partMu.Lock()
			_, ok := s.known[name]
			s.partMu.Unlock()
			if ok {
				continue
			}
			sql := fmt.Sprintf(
				`CREATE TABLE IF NOT EXISTS %s PARTITION OF %s FOR VALUES FROM ('%s') TO ('%s')`,
				pgIdent(name), pgIdent(t.name), d.Format(time.RFC3339), d.AddDate(0, 0, 1).Format(time.RFC3339))
			if _, err := s.pool.Exec(ctx, sql); err != nil {
				return fmt.Errorf("创建分区 %s: %w", name, err)
			}
			s.partMu.Lock()
			s.known[name] = struct{}{}
			s.partMu.Unlock()
		}
	}
	return nil
}

// DropOldPartitions 删除超过保留期的分区。返回删除的分区名。
func (s *Store) DropOldPartitions(ctx context.Context, now time.Time) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.relname, p.relname
		FROM pg_inherits i
		JOIN pg_class c ON c.oid = i.inhrelid
		JOIN pg_class p ON p.oid = i.inhparent
		JOIN pg_namespace n ON n.oid = p.relnamespace
		WHERE n.nspname = current_schema()
		  AND p.relname = ANY($1)`, []string{"flow_events", "dns_events", "traffic_events", "snapshots_1m"})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type victim struct {
		child, parent string
		day           time.Time
	}
	var victims []victim
	for rows.Next() {
		var child, parent string
		if err := rows.Scan(&child, &parent); err != nil {
			return nil, err
		}
		day, ok := parsePartitionDay(child)
		if !ok {
			continue
		}
		days := s.retentionFlowDays
		if parent == "snapshots_1m" {
			days = s.retentionSnapshotDays
		}
		if day.AddDate(0, 0, days).Before(dayUTC(now)) {
			victims = append(victims, victim{child, parent, day})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var dropped []string
	for _, v := range victims {
		if _, err := s.pool.Exec(ctx, "DROP TABLE IF EXISTS "+pgIdent(v.child)); err != nil {
			return dropped, fmt.Errorf("删除分区 %s: %w", v.child, err)
		}
		s.partMu.Lock()
		delete(s.known, v.child)
		s.partMu.Unlock()
		dropped = append(dropped, v.child)
	}
	return dropped, nil
}

// PurgeOldAggregates 删除超出保留期的预聚合行。
func (s *Store) PurgeOldAggregates(ctx context.Context, now time.Time) error {
	type job struct {
		table string
		days  int
	}
	jobs := []job{{"agg_1m", 7}, {"agg_1h", 180}, {"agg_1d", 730}}
	for _, j := range jobs {
		cutoff := dayUTC(now).AddDate(0, 0, -j.days)
		if _, err := s.pool.Exec(ctx,
			fmt.Sprintf("DELETE FROM %s WHERE bucket < $1", j.table), cutoff); err != nil {
			return fmt.Errorf("清理 %s: %w", j.table, err)
		}
	}
	return nil
}

// Maintain 是后台维护任务：建未来分区、删过期分区与聚合。
func (s *Store) Maintain(ctx context.Context, now time.Time) error {
	if err := s.EnsurePartitions(ctx, now.AddDate(0, 0, -2), now.AddDate(0, 0, 8)); err != nil {
		return err
	}
	if _, err := s.DropOldPartitions(ctx, now); err != nil {
		return err
	}
	return s.PurgeOldAggregates(ctx, now)
}

// RunMaintenance 启动后台循环；ctx 取消时退出。
func (s *Store) RunMaintenance(ctx context.Context, every time.Duration) {
	_ = s.Maintain(ctx, time.Now().UTC())
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			if err := s.Maintain(ctx, now.UTC()); err != nil && ctx.Err() == nil {
				fmt.Printf("维护任务失败: %v\n", err)
			}
		}
	}
}

// CleanupExpired 清理死信（保留 30 天）。
func (s *Store) CleanupExpired(ctx context.Context, now time.Time) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM ingest_errors WHERE received_at < $1`,
		now.AddDate(0, 0, -30))
	return err
}

func partitionName(table string, day time.Time) string {
	return table + "_p" + day.Format("20060102")
}

func parsePartitionDay(name string) (time.Time, bool) {
	i := strings.LastIndex(name, "_p")
	if i < 0 || len(name) < i+10 {
		return time.Time{}, false
	}
	d, err := time.ParseInLocation("20060102", name[i+2:i+10], time.UTC)
	if err != nil {
		return time.Time{}, false
	}
	return d, true
}

func dayUTC(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func pgIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
