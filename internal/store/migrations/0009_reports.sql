CREATE TABLE IF NOT EXISTS report_schedules (
    id           bigserial PRIMARY KEY,
    name         text NOT NULL,
    kind         text NOT NULL DEFAULT 'summary',
    params       text NOT NULL DEFAULT '{}',
    interval_hours integer NOT NULL DEFAULT 24,
    webhook      text NOT NULL DEFAULT '',
    enabled      boolean NOT NULL DEFAULT true,
    last_run_at  timestamptz,
    last_status  text,
    last_report  text,
    created_by   text NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS report_schedules_due_idx ON report_schedules (enabled, last_run_at);
