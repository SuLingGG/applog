# applog 第一轮落地计划

> 依据：`applog-handoff.md`、`applog-report.md`、appdpi `log-records.md` / `logx.md`。
> 不改 appdpi 契约，不做 P2，不先做完整 UI。

## 1. 目录结构

```text
applog/
├── cmd/applog/main.go            # 单二进制：ingest + API + 静态前端
├── internal/
│   ├── config/                   # 环境变量配置
│   ├── model/                    # 记录信封与 8 类记录（缺字段用指针，缺失≠0）
│   ├── store/                    # pgx：迁移、分区、入库、聚合、查询
│   │   └── migrations/*.sql      # 内嵌迁移，启动时执行
│   ├── ingest/                   # POST /v1/ingest：gzip、Bearer、NDJSON、幂等
│   └── api/                      # /api/v1/*：JWT、总览、Top、会话、DNS、设备
├── web/                          # pure-admin-thin + Element Plus + ECharts + vxe-table
├── deploy/                       # docker-compose、nginx
├── scripts/                      # 回放真实 NDJSON 的 e2e 脚本
└── tests/fixtures/               # appdpi 真实 NDJSON 样例（gzip 由脚本生成）
```

## 2. 数据库 schema

维度表：`devices`、`apps`、`domains`、`interfaces`、`ingest_batches`。

事实表（全部 `PARTITION BY RANGE (ts)`，按 UTC 天分区）：

| 表 | 来源 | 保留 |
|---|---|---|
| `flow_events` | `flow` 事件 | 30 天 |
| `dns_events` | `dns` 事件 | 30 天 |
| `traffic_events` | `traffic` 事件 | 30 天 |
| `snapshots_1m` | `ip/app/domain/peer` 状态快照 | 1 年 |

幂等：每张事实表唯一索引 `(sender, boot, seq, ts)`；`ON CONFLICT DO NOTHING`，
只有真正插入的记录才推进聚合，重放不会重复计数。

`snapshots_1m` 保留原始累计 counters，同时写入由相邻快照计算的
`d_* / rate_*`（缺前一条快照时 delta=0，不编造速率）。重启（`boot` 变化）
或 counter 回绕按新基线处理。

预聚合：`agg_1m` / `agg_1h` / `agg_1d`，维度 `kind ∈ {dev, app, domain, peer, port}`，
入库时同一份 delta 同时 upsert 三个粒度：

- `bytes_in/out/total`、`pkts`、`flows`、`samples`
- `conns_max`（快照 `conns` 取 max）
- `rate_in_max` / `rate_out_max`（由 cumulative counters 算出的 bps 取 max）
- 查询按时间范围自动选粒度：≤2h 用 1m，≤10d 用 1h，更长用 1d

## 3. API

```text
POST /v1/ingest                 gzip NDJSON + Bearer，提交成功才 2xx
POST /api/v1/auth/login         单管理员登录，HMAC token
GET  /api/v1/overview           KPI + 趋势 + 4 个 Top + 协议分布 + 采样声明
GET  /api/v1/top?dim=&metric=   app/domain/peer/dev/port，服务端分页
GET  /api/v1/sessions           flow_events keyset 分页 + 过滤
GET  /api/v1/dns                DNS keyset 分页
GET  /api/v1/traffic            策略命中事件
GET  /api/v1/devices            设备与能力/采样
GET  /api/v1/quality            接入质量（batch/延迟/丢弃/采样）
GET  /healthz                   PG ping
```

## 4. 第一轮页面

1. 登录页（pure-admin-thin 自带，接 `/api/v1/auth/login`）
2. 总览页：KPI 卡、上下行/连接数趋势折线、应用/域名/对端 Top 表格、协议饼图、采样徽标
3. Top 排名页：维度切换 + 时间范围 + 指标切换 + vxe-table 服务端分页
4. 会话查询页：QueryForm + vxe-table 服务端分页 + 详情抽屉（起止、质量、接口、MAC）

## 5. 验收路径

```sh
# 1) 真实 appdpi NDJSON（gzip）→ ingest → PG
scripts/replay.sh http://127.0.0.1:8080 <token> tests/fixtures
# 2) 重复回放，总览计数不变
# 3) 停 applog，appdpi spool 保留；起 applog，补发成功
# 4) curl 总览 / Top / 会话；前端 build
go test ./...
```

## 6. 明确不做

P2 全部、appdpi 代码修改、完整 UI、冷数据 S3/Parquet、多租户、多节点。
