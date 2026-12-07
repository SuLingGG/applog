-- applog 初始 schema
-- 事实表按 UTC 天 RANGE 分区，分区由程序启动时/入库前创建，保留期由后台任务删除。
-- 字段缺失用 NULL（不是 0）：capabilities 里没有的字段一律不参与统计。

CREATE TABLE IF NOT EXISTS schema_migrations (
    version    integer PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------- 维度

CREATE TABLE IF NOT EXISTS devices (
    sender              text PRIMARY KEY,
    first_seen          timestamptz NOT NULL DEFAULT now(),
    last_seen           timestamptz NOT NULL DEFAULT now(),
    schema_version      integer,
    engine              text,
    rulepack            text,
    apps_loaded         integer,
    rules_loaded        integer,
    app_top_n           integer,
    geoip               text,
    sampling            jsonb,
    capabilities        jsonb,
    capabilities_by_type jsonb,
    types               jsonb,
    intervals           jsonb,
    updated_at          timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS apps (
    app_id     bigint PRIMARY KEY,
    name       text NOT NULL DEFAULT '',
    name_zh    text NOT NULL DEFAULT '',
    category   text NOT NULL DEFAULT '',
    cat_id     integer,
    flags      integer,
    first_seen timestamptz NOT NULL DEFAULT now(),
    last_seen  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS apps_name_idx ON apps (name);
CREATE INDEX IF NOT EXISTS apps_name_zh_idx ON apps (name_zh);

CREATE TABLE IF NOT EXISTS domains (
    domain     text PRIMARY KEY,
    app_id     bigint,
    app_name   text,
    first_seen timestamptz NOT NULL DEFAULT now(),
    last_seen  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS interfaces (
    sender     text NOT NULL,
    ifname     text NOT NULL,
    first_seen timestamptz NOT NULL DEFAULT now(),
    last_seen  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (sender, ifname)
);

-- 每次 ingest 请求一行；失败请求也会尽力记录（status='failed'）。
CREATE TABLE IF NOT EXISTS ingest_batches (
    id               bigserial PRIMARY KEY,
    received_at      timestamptz NOT NULL DEFAULT now(),
    remote_addr      text,
    content_encoding text,
    bytes_received   bigint NOT NULL DEFAULT 0,
    records_total    integer NOT NULL DEFAULT 0,
    accepted         integer NOT NULL DEFAULT 0,
    duplicates       integer NOT NULL DEFAULT 0,
    rejected         integer NOT NULL DEFAULT 0,
    expired          integer NOT NULL DEFAULT 0,
    senders          text[],
    types            text[],
    status           text NOT NULL,
    error            text,
    duration_ms      integer NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS ingest_batches_received_idx ON ingest_batches (received_at DESC);

-- 解析失败/不合法记录进死信，避免一条坏记录堵死 appdpi spool。
CREATE TABLE IF NOT EXISTS ingest_errors (
    id          bigserial PRIMARY KEY,
    batch_id    bigint,
    received_at timestamptz NOT NULL DEFAULT now(),
    sender      text,
    boot        bigint,
    type        text,
    seq         bigint,
    reason      text NOT NULL,
    line        text
);
CREATE INDEX IF NOT EXISTS ingest_errors_received_idx ON ingest_errors (received_at DESC);

-- ---------------------------------------------------------------- 事件

CREATE TABLE IF NOT EXISTS flow_events (
    id            bigserial,
    sender        text NOT NULL,
    boot          bigint NOT NULL,
    seq           bigint NOT NULL,
    ts            timestamptz NOT NULL,
    dev           text NOT NULL DEFAULT '',
    peer          text NOT NULL DEFAULT '',
    ipver         smallint,
    proto         smallint,
    sport         integer,
    dport         integer,
    app_id        bigint,
    app_name      text,
    app_name_zh   text,
    app_category  text,
    app_cat_id    integer,
    domain        text,
    pkts_c2s      bigint,
    pkts_s2c      bigint,
    bytes_c2s     bigint,
    bytes_s2c     bigint,
    bytes_total   bigint,
    dur_ms        bigint,
    first_seen_ms bigint,
    last_seen_ms  bigint,
    end_ts        bigint,
    tcp_state     smallint,
    rtt_us        integer,
    clnt_us       integer,
    mss           integer,
    retrans_c2s   integer,
    retrans_s2c   integer,
    ifname        text,
    mac           text,
    trunc         smallint,
    received_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (ts, id)
) PARTITION BY RANGE (ts);

CREATE UNIQUE INDEX IF NOT EXISTS flow_events_idem_idx
    ON flow_events (sender, boot, seq, ts);
CREATE INDEX IF NOT EXISTS flow_events_dev_ts_idx ON flow_events (dev, ts DESC);
CREATE INDEX IF NOT EXISTS flow_events_peer_ts_idx ON flow_events (peer, ts DESC);
CREATE INDEX IF NOT EXISTS flow_events_app_ts_idx ON flow_events (app_id, ts DESC);
CREATE INDEX IF NOT EXISTS flow_events_dport_ts_idx ON flow_events (dport, ts DESC);

CREATE TABLE IF NOT EXISTS dns_events (
    id           bigserial,
    sender       text NOT NULL,
    boot         bigint NOT NULL,
    seq          bigint NOT NULL,
    ts           timestamptz NOT NULL,
    dev          text NOT NULL DEFAULT '',
    peer         text NOT NULL DEFAULT '',
    qname        text NOT NULL DEFAULT '',
    qtype        smallint,
    a            text,
    app_id       bigint,
    app_name     text,
    app_category text,
    app_cat_id   integer,
    rcode        smallint,
    mac          text,
    trunc        smallint,
    received_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (ts, id)
) PARTITION BY RANGE (ts);

CREATE UNIQUE INDEX IF NOT EXISTS dns_events_idem_idx
    ON dns_events (sender, boot, seq, ts);
CREATE INDEX IF NOT EXISTS dns_events_ts_idx ON dns_events (ts DESC);
CREATE INDEX IF NOT EXISTS dns_events_dev_ts_idx ON dns_events (dev, ts DESC);
CREATE INDEX IF NOT EXISTS dns_events_qname_ts_idx ON dns_events (qname, ts DESC);

CREATE TABLE IF NOT EXISTS traffic_events (
    id          bigserial,
    sender      text NOT NULL,
    boot        bigint NOT NULL,
    seq         bigint NOT NULL,
    ts          timestamptz NOT NULL,
    wall_time   text,
    kind        text,
    dev         text NOT NULL DEFAULT '',
    dst         text NOT NULL DEFAULT '',
    sport       integer,
    dport       integer,
    proto       smallint,
    appname     text,
    appcname    text,
    policy_id   integer,
    description text,
    mode        text,
    received_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (ts, id)
) PARTITION BY RANGE (ts);

CREATE UNIQUE INDEX IF NOT EXISTS traffic_events_idem_idx
    ON traffic_events (sender, boot, seq, ts);
CREATE INDEX IF NOT EXISTS traffic_events_ts_idx ON traffic_events (ts DESC);

-- 状态快照：ip / app / domain / peer 各类一条记录一行。
-- *_bytes 等原始列是累计值；d_* 是相邻两条快照算出的增量；rate_* 是 bps。
CREATE TABLE IF NOT EXISTS snapshots_1m (
    id            bigserial,
    sender        text NOT NULL,
    boot          bigint NOT NULL,
    seq           bigint NOT NULL,
    ts            timestamptz NOT NULL,
    kind          text NOT NULL,
    dev           text NOT NULL DEFAULT '',
    peer          text NOT NULL DEFAULT '',
    domain        text NOT NULL DEFAULT '',
    app_id        bigint NOT NULL DEFAULT 0,
    app_name      text,
    app_name_zh   text,
    app_category  text,
    app_cat_id    integer,
    ipver         smallint,
    conns         bigint,
    in_bytes      bigint,
    out_bytes     bigint,
    in_pkts       bigint,
    out_pkts      bigint,
    flows         bigint,
    bytes         bigint,
    pkts          bigint,
    hits          bigint,
    in_bps        bigint,
    out_bps       bigint,
    in_bps_1s     bigint,
    out_bps_1s    bigint,
    in_bps_60s    bigint,
    out_bps_60s   bigint,
    online_ms     bigint,
    live          smallint,
    top_app       bigint,
    top_app_name  text,
    top_app_bytes bigint,
    app_bytes     bigint,
    url_live      smallint,
    last_seen     bigint,
    trunc         smallint,
    d_in_bytes    bigint,
    d_out_bytes   bigint,
    d_bytes       bigint,
    d_pkts        bigint,
    d_flows       bigint,
    d_hits        bigint,
    d_dur_ms      bigint,
    rate_in_bps   bigint,
    rate_out_bps  bigint,
    rate_bps      bigint,
    prev_ts       timestamptz,
    received_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (ts, id)
) PARTITION BY RANGE (ts);

CREATE UNIQUE INDEX IF NOT EXISTS snapshots_1m_idem_idx
    ON snapshots_1m (sender, boot, kind, seq, ts);
CREATE INDEX IF NOT EXISTS snapshots_1m_entity_idx
    ON snapshots_1m (sender, kind, dev, app_id, peer, domain, ts DESC);

-- 每个快照实体的最新状态：用于算相邻快照增量、识别乱序/重复快照。
-- 这张表不按时间分区，只在入库时 upsert，规模 = 实体数。
CREATE TABLE IF NOT EXISTS snapshot_state (
    sender     text NOT NULL,
    kind       text NOT NULL,
    dev        text NOT NULL DEFAULT '',
    app_id     bigint NOT NULL DEFAULT 0,
    peer       text NOT NULL DEFAULT '',
    domain     text NOT NULL DEFAULT '',
    last_ts    timestamptz NOT NULL,
    last_boot  bigint NOT NULL,
    last_seq   bigint NOT NULL,
    in_bytes   bigint,
    out_bytes  bigint,
    in_pkts    bigint,
    out_pkts   bigint,
    flows      bigint,
    bytes      bigint,
    pkts       bigint,
    hits       bigint,
    conns      bigint,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (sender, kind, dev, app_id, peer, domain)
);

-- ---------------------------------------------------------------- 预聚合
-- kind: dev / app / domain / peer（来自状态快照） / port（来自 flow 事件）
-- 同一份增量同时写 1m / 1h / 1d，查询按时间范围选择粒度。

CREATE TABLE IF NOT EXISTS agg_1m (
    bucket       timestamptz NOT NULL,
    kind         text NOT NULL,
    sender       text NOT NULL DEFAULT '',
    dev          text NOT NULL DEFAULT '',
    app_id       bigint NOT NULL DEFAULT 0,
    peer         text NOT NULL DEFAULT '',
    domain       text NOT NULL DEFAULT '',
    dport        integer NOT NULL DEFAULT 0,
    proto        integer NOT NULL DEFAULT 0,
    app_name     text NOT NULL DEFAULT '',
    app_name_zh  text NOT NULL DEFAULT '',
    app_category text NOT NULL DEFAULT '',
    bytes_in     bigint NOT NULL DEFAULT 0,
    bytes_out    bigint NOT NULL DEFAULT 0,
    bytes_total  bigint NOT NULL DEFAULT 0,
    pkts         bigint NOT NULL DEFAULT 0,
    flows        bigint NOT NULL DEFAULT 0,
    hits         bigint NOT NULL DEFAULT 0,
    conns_max    bigint NOT NULL DEFAULT 0,
    conns_last   bigint NOT NULL DEFAULT 0,
    rate_in_max  bigint NOT NULL DEFAULT 0,
    rate_out_max bigint NOT NULL DEFAULT 0,
    samples      integer NOT NULL DEFAULT 0,
    PRIMARY KEY (bucket, kind, sender, dev, app_id, peer, domain, dport, proto)
);
CREATE INDEX IF NOT EXISTS agg_1m_kind_bucket_idx ON agg_1m (kind, bucket);

CREATE TABLE IF NOT EXISTS agg_1h (LIKE agg_1m INCLUDING ALL);
CREATE TABLE IF NOT EXISTS agg_1d (LIKE agg_1m INCLUDING ALL);
