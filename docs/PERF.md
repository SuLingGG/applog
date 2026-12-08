# 性能基线（S6）

> 目的：验证 30 天、百万级会话量级下 Top/会话/总览仍在 SLO 内，并确认查询走分区索引。
> 数据是合成的，不代表具体硬件的绝对上限；结论用于发现全表扫、错误粒度等结构性问题。

## 数据集

- `scripts/loadgen.sql` 生成最近 30 天 flow 事件，共 **1,020,003** 行；每天约 3.4 万条。
- 同时写入 `agg_1d` 的 app/dev 维度共 4,500 行。
- 本地 PG 18.7、NVMe、单机；每张 flow 分区按主键 `(ts,id)` 与业务索引。
- 加载后执行 `ANALYZE flow_events` / `ANALYZE agg_1d`。

```sh
APPLOG_TEST_DSN='postgres://applog@127.0.0.1:55432/applog_dev2?sslmode=disable' scripts/loadgen.sh
```

> 脚本会追加数据，重复执行会重复计数；压测前用独立库或先清理。

## 结果（25 次请求，本机回环）

| 场景 | p50 | p95 | max |
|---|---|---|---|
| Top 30d（dim=app） | 1 ms | **2 ms** | 16 ms |
| 会话 7d（limit=20） | 1 ms | **1 ms** | 17 ms |
| 总览 30d | 7 ms | **9 ms** | 19 ms |
| 接口 30d（ifname） | 380 ms | **397 ms** | 417 ms |
| 会话 1d（limit=20） | 1 ms | **1 ms** | 1 ms |

SLO：30d Top < 2s、7d 会话 < 3s —— 远低于目标。Top 的 p95 主要受 LIMIT 20 的 top-N 排序影响。
接口维度没有预聚合，直接扫 30 天 flow_events；102 万行时 p95 397ms，仍低于 2s，但明显高于聚合表。

## 查询计划

会话 7d：

```text
Limit -> Append (Subplans Removed: 30)
  -> Index Scan Backward using flow_events_p20261208_pkey
       Index Cond: ts >= now()-'7 days' AND ts < now()
```

Top 30d：

```text
Limit -> Sort (top-N heapsort)
  -> WindowAgg -> HashAggregate
       -> Bitmap Heap Scan on agg_1d
            -> Bitmap Index Scan on agg_1d_kind_bucket_idx
                 Index Cond: kind='app' AND bucket >= now()-'30 days' AND bucket < now()
```

两条路径都没有 `Seq Scan on flow_events` / `agg_1d` 全表扫；时间条件参与分区裁剪与索引条件。

## 说明

- 查询时间范围由前端预设限制在 30 天；自定义更早区间会走更大的 `agg_1d` 扫描，数据量随天数线性增长。
- 会话按 `(ts,id)` keyset 分页，不深翻 OFFSET；本基线只测首页，深页成本主要由索引范围决定。
- 结果依赖数据分布（app/device 基数）；生产导入真实 appdpi 数据后应重跑并对比。
