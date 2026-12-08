-- appdpi 日志契约 v2：flow/dns 补齐区县；traffic 收敛 canonical body 全字段。
ALTER TABLE flow_events
    ADD COLUMN IF NOT EXISTS district text;
ALTER TABLE dns_events
    ADD COLUMN IF NOT EXISTS district text;

ALTER TABLE traffic_events
    ADD COLUMN IF NOT EXISTS schema smallint,
    ADD COLUMN IF NOT EXISTS phase text,
    ADD COLUMN IF NOT EXISTS hit_ts bigint,
    ADD COLUMN IF NOT EXISTS flow_id text,
    ADD COLUMN IF NOT EXISTS action text,
    ADD COLUMN IF NOT EXISTS rule_desc text,
    ADD COLUMN IF NOT EXISTS sched text,
    ADD COLUMN IF NOT EXISTS ipver smallint,
    ADD COLUMN IF NOT EXISTS ifname text,
    ADD COLUMN IF NOT EXISTS app_id bigint,
    ADD COLUMN IF NOT EXISTS app_category text,
    ADD COLUMN IF NOT EXISTS app_cat_id integer,
    ADD COLUMN IF NOT EXISTS app_flags integer,
    ADD COLUMN IF NOT EXISTS app_source text,
    ADD COLUMN IF NOT EXISTS domain text,
    ADD COLUMN IF NOT EXISTS domain_source text,
    ADD COLUMN IF NOT EXISTS src_mac text,
    ADD COLUMN IF NOT EXISTS src_host text,
    ADD COLUMN IF NOT EXISTS district text,
    ADD COLUMN IF NOT EXISTS geo_iso text,
    ADD COLUMN IF NOT EXISTS geo_source text,
    ADD COLUMN IF NOT EXISTS pipe integer,
    ADD COLUMN IF NOT EXISTS pipe_name text,
    ADD COLUMN IF NOT EXISTS ttl_s integer,
    ADD COLUMN IF NOT EXISTS pri integer,
    ADD COLUMN IF NOT EXISTS tos integer,
    ADD COLUMN IF NOT EXISTS duration_ms bigint,
    ADD COLUMN IF NOT EXISTS first_seen_ms bigint,
    ADD COLUMN IF NOT EXISTS last_seen_ms bigint,
    ADD COLUMN IF NOT EXISTS bytes_c2s bigint,
    ADD COLUMN IF NOT EXISTS bytes_s2c bigint,
    ADD COLUMN IF NOT EXISTS pkts_c2s bigint,
    ADD COLUMN IF NOT EXISTS pkts_s2c bigint,
    ADD COLUMN IF NOT EXISTS rtt_us integer,
    ADD COLUMN IF NOT EXISTS clnt_us integer,
    ADD COLUMN IF NOT EXISTS mss integer,
    ADD COLUMN IF NOT EXISTS retrans_c2s integer,
    ADD COLUMN IF NOT EXISTS retrans_s2c integer,
    ADD COLUMN IF NOT EXISTS ja3_known integer,
    ADD COLUMN IF NOT EXISTS tcp_state integer,
    ADD COLUMN IF NOT EXISTS rulepack text;

CREATE INDEX IF NOT EXISTS traffic_events_phase_idx ON traffic_events (phase, ts DESC);
CREATE INDEX IF NOT EXISTS traffic_events_action_idx ON traffic_events (action, ts DESC);
CREATE INDEX IF NOT EXISTS traffic_events_policy_idx ON traffic_events (policy_id, ts DESC);
CREATE INDEX IF NOT EXISTS traffic_events_flow_idx ON traffic_events (flow_id) WHERE flow_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS traffic_events_country_idx ON traffic_events (country, ts DESC);
