-- 0003 上线前已存在的 ip 快照，回填一次设备资产最新态。
INSERT INTO device_assets
    (sender, dev, hostname, mac, bridge, vendor, vlan, ipver, inblacklist,
     online_ms, live, conns, in_bytes, out_bytes, in_bps, out_bps, last_ts)
SELECT DISTINCT ON (sender, dev)
       sender, dev, hostname, mac, bridge, vendor, vlan, ipver, inblacklist,
       online_ms, live, conns, in_bytes, out_bytes, in_bps, out_bps, ts
FROM snapshots_1m
WHERE kind = 'ip'
ORDER BY sender, dev, ts DESC
ON CONFLICT (sender, dev) DO NOTHING;
