-- 资产首次出现时间，用于“新设备”判断；老数据用最早 ip 快照回填。
ALTER TABLE device_assets ADD COLUMN IF NOT EXISTS first_seen timestamptz;
UPDATE device_assets a SET first_seen = COALESCE(
    (SELECT min(s.ts) FROM snapshots_1m s
      WHERE s.sender=a.sender AND s.dev=a.dev AND s.kind='ip'), a.last_ts)
WHERE a.first_seen IS NULL;
