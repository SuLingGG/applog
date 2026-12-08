package store

import (
	"context"
	"time"
)

// AuditEntry 是一条管理操作审计。detail 只放结构化摘要，禁止写密码/token。
type AuditEntry struct {
	ID       int64     `json:"id"`
	TS       time.Time `json:"ts"`
	Username string    `json:"username"`
	Action   string    `json:"action"`
	Target   string    `json:"target,omitempty"`
	IP       string    `json:"ip,omitempty"`
	Result   string    `json:"result"`
	Detail   string    `json:"detail,omitempty"`
}

// AddAudit 尽力写入审计；调用方不应因为审计失败而回滚已完成的业务操作。
func (s *Store) AddAudit(ctx context.Context, e AuditEntry) error {
	if e.Result == "" {
		e.Result = "ok"
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO audit_log (username,action,target,ip,result,detail)
		VALUES ($1,$2,$3,$4,$5,$6)`, e.Username, e.Action, e.Target, e.IP, e.Result, e.Detail)
	return err
}

// ListAudit 返回最近审计；limit 上限 200。
func (s *Store) ListAudit(ctx context.Context, action string, limit int) ([]AuditEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	sql := `SELECT id, ts, username, action, target, ip, result, detail FROM audit_log`
	args := []any{}
	if action != "" {
		sql += ` WHERE action=$1`
		args = append(args, action)
	}
	sql += ` ORDER BY id DESC LIMIT $` + itoa(len(args)+1)
	args = append(args, limit)
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuditEntry{}
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.TS, &e.Username, &e.Action, &e.Target, &e.IP, &e.Result, &e.Detail); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
