-- 可选地理/运营商字段：appdpi 未提供时保持 NULL，展示为“未知”，不补零/不推断。
ALTER TABLE flow_events
    ADD COLUMN IF NOT EXISTS country text,
    ADD COLUMN IF NOT EXISTS province text,
    ADD COLUMN IF NOT EXISTS city text,
    ADD COLUMN IF NOT EXISTS isp text,
    ADD COLUMN IF NOT EXISTS asn bigint;
ALTER TABLE dns_events
    ADD COLUMN IF NOT EXISTS country text,
    ADD COLUMN IF NOT EXISTS province text,
    ADD COLUMN IF NOT EXISTS city text,
    ADD COLUMN IF NOT EXISTS isp text,
    ADD COLUMN IF NOT EXISTS asn bigint;
ALTER TABLE traffic_events
    ADD COLUMN IF NOT EXISTS country text,
    ADD COLUMN IF NOT EXISTS province text,
    ADD COLUMN IF NOT EXISTS city text,
    ADD COLUMN IF NOT EXISTS isp text,
    ADD COLUMN IF NOT EXISTS asn bigint;
