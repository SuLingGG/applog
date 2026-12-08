-- 消费 appdpi ip 快照里的资产字段（此前只用了流量/连接数，主机名/MAC/网桥等被丢弃）。
ALTER TABLE snapshots_1m
    ADD COLUMN IF NOT EXISTS app_flags integer,
    ADD COLUMN IF NOT EXISTS bridge text,
    ADD COLUMN IF NOT EXISTS mac text,
    ADD COLUMN IF NOT EXISTS hostname text,
    ADD COLUMN IF NOT EXISTS vlan integer,
    ADD COLUMN IF NOT EXISTS vendor text,
    ADD COLUMN IF NOT EXISTS inblacklist integer;

-- 每 (sender, dev) 的最新资产状态；由 ip 快照驱动，供设备资产页/下钻使用。
CREATE TABLE IF NOT EXISTS device_assets (
    sender      text NOT NULL,
    dev         text NOT NULL,
    hostname    text,
    mac         text,
    bridge      text,
    vendor      text,
    vlan        integer,
    ipver       integer,
    inblacklist integer,
    online_ms   bigint,
    live        integer,
    conns       bigint,
    in_bytes    bigint,
    out_bytes   bigint,
    in_bps      bigint,
    out_bps     bigint,
    last_ts     timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (sender, dev)
);
CREATE INDEX IF NOT EXISTS device_assets_last_idx ON device_assets (last_ts DESC);
CREATE INDEX IF NOT EXISTS device_assets_hostname_idx ON device_assets (hostname);
