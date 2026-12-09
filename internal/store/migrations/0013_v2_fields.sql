-- appdpi v2：DNS 查询/应答配对、flow 生命周期与识别来源、ip 速率有效性、peer 地理。
-- 全部为 additive；历史行为 NULL，不能补 0，也不能据此推断 direction。

ALTER TABLE dns_events
    ADD COLUMN IF NOT EXISTS direction text,
    ADD COLUMN IF NOT EXISTS dns_id integer,
    ADD COLUMN IF NOT EXISTS query_ts bigint,
    ADD COLUMN IF NOT EXISTS elapsed_ms integer,
    ADD COLUMN IF NOT EXISTS status text,
    ADD COLUMN IF NOT EXISTS answers_count integer,
    ADD COLUMN IF NOT EXISTS min_ttl integer,
    ADD COLUMN IF NOT EXISTS aaaa text,
    ADD COLUMN IF NOT EXISTS cname text,
    ADD COLUMN IF NOT EXISTS query_size integer,
    ADD COLUMN IF NOT EXISTS response_size integer,
    ADD COLUMN IF NOT EXISTS tc smallint;

CREATE INDEX IF NOT EXISTS dns_events_direction_ts_idx ON dns_events (direction, ts DESC);
CREATE INDEX IF NOT EXISTS dns_events_peer_ts_idx ON dns_events (peer, ts DESC);
CREATE INDEX IF NOT EXISTS dns_events_pair_idx ON dns_events (dns_id, dev, peer, qname, qtype, query_ts);

ALTER TABLE flow_events
    ADD COLUMN IF NOT EXISTS flow_id text,
    ADD COLUMN IF NOT EXISTS app_source text,
    ADD COLUMN IF NOT EXISTS domain_source text,
    ADD COLUMN IF NOT EXISTS sni text,
    ADD COLUMN IF NOT EXISTS host text,
    ADD COLUMN IF NOT EXISTS tls_version integer,
    ADD COLUMN IF NOT EXISTS vlan integer,
    ADD COLUMN IF NOT EXISTS close_reason text;

CREATE INDEX IF NOT EXISTS flow_events_flow_idx ON flow_events (sender, boot, flow_id) WHERE flow_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS flow_events_close_idx ON flow_events (close_reason, ts DESC);
CREATE INDEX IF NOT EXISTS flow_events_source_idx ON flow_events (app_source, domain_source, ts DESC);
CREATE INDEX IF NOT EXISTS flow_events_vlan_idx ON flow_events (vlan, ts DESC) WHERE vlan IS NOT NULL;

ALTER TABLE snapshots_1m
    ADD COLUMN IF NOT EXISTS rate_1s_valid smallint,
    ADD COLUMN IF NOT EXISTS rate_60s_valid smallint;

ALTER TABLE device_assets
    ADD COLUMN IF NOT EXISTS in_bps_1s bigint,
    ADD COLUMN IF NOT EXISTS out_bps_1s bigint,
    ADD COLUMN IF NOT EXISTS in_bps_60s bigint,
    ADD COLUMN IF NOT EXISTS out_bps_60s bigint,
    ADD COLUMN IF NOT EXISTS rate_1s_valid smallint,
    ADD COLUMN IF NOT EXISTS rate_60s_valid smallint;

-- peer 快照是 Top N 的最新态；单独维度表避免给 agg 主键加高基数地理字段。
CREATE TABLE IF NOT EXISTS peer_geo (
    sender     text NOT NULL,
    peer       text NOT NULL,
    country    text,
    province   text,
    city       text,
    district   text,
    isp        text,
    geo_iso    text,
    geo_source text,
    last_ts    timestamptz NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (sender, peer)
);
CREATE INDEX IF NOT EXISTS peer_geo_iso_idx ON peer_geo (geo_iso);
CREATE INDEX IF NOT EXISTS peer_geo_last_idx ON peer_geo (last_ts DESC);
