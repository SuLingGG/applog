# applog

appdpi 流量日志的接收、存储与查询服务。Go 单二进制同时承担 ingest 与管理 API，
PostgreSQL 做热存储（按天分区 + 预聚合），Vue 3（pure-admin-thin）做前端。

> 第一轮：`appdpi → applog ingest → PostgreSQL → 总览 / Top / 会话`；
> S2 追加 DNS、策略事件、内网设备详情、数据质量页。
> 不做 P2（URL/身份/终端/认证/配额/DPI 执行），不修改 appdpi 日志契约。

## 架构

```text
appdpi ── HTTP gzip NDJSON ──▶ nginx (TLS 终止) ──▶ applog :8080
                                                      ├── PostgreSQL（热数据）
                                                      └── 静态前端 web/dist

浏览器 ── HTTPS ──▶ nginx ──▶ /api/v1/* ──▶ PostgreSQL
```

- appdpi 只支持 `http://`；TLS 由 nginx 终止。
- ingest 只有在事务提交成功后才返回 2xx；失败返回 5xx，appdpi 保留 spool 重试。
- 幂等键：`(sender, boot, t, seq)`（快照表额外带 `kind`，因为四类快照同表）。

## 快速开始（本地开发）

依赖：Go 1.25+、PostgreSQL 16/17（开发机 18 也可）、Node 22 + pnpm。

```sh
# 1. 数据库
createdb applog
export APPLOG_DSN='postgres://applog@127.0.0.1:5432/applog?sslmode=disable'
export APPLOG_INGEST_TOKEN=dev-token
export APPLOG_JWT_SECRET=dev-secret

# 2. 启动后端（自动迁移 + 建分区）
go run ./cmd/applog -listen :8080

# 3. 前端
cd web && pnpm install && pnpm build && cd ..
# 后端直接托管 web/dist，访问 http://127.0.0.1:8080

# 4. 用 appdpi 真实 NDJSON 回放（gzip 逐文件 POST）
scripts/replay.sh http://127.0.0.1:8080/v1/ingest dev-token tests/fixtures/real
scripts/replay.sh http://127.0.0.1:8080/v1/ingest dev-token tests/fixtures/derived
```

默认登录 `admin/admin`。首次启动时按 `APPLOG_ADMIN_USER` / `APPLOG_ADMIN_PASSWORD` 创建管理员；之后改环境变量不会覆盖已有密码，请用改密接口或重建用户。viewer 账号只读，admin 可管理用户。

开发时也可以 `cd web && pnpm dev`，Vite 会把 `/api`、`/v1` 代理到 `127.0.0.1:8080`。

### 生成真实样例

```sh
cd /home/suling/Workspace/panabit-appdpi
./appdpi capture --pcap tests/appdpi-e2e.pcap --rulepack rules/panabit.rulepack \
  --log-ip 1 --log-flow 1 --log-app 1 --log-peer 1 --log-domain 1 --log-dns 1 \
  --log-dir /tmp/applog-fixture
# 复制到 applog/tests/fixtures/real/
```

`tests/fixtures/derived/` 是在真实样例上把累计计数器增加一拍（`ts+60`、`seq+10`）
得到的第二拍快照，仅用于验证增量/速率/幂等；不是 appdpi 原始输出。

## 页面

| 页面 | 路由 | 说明 |
|---|---|---|
| 总览 | `/dashboard` | KPI、上下行/连接趋势、4 个 Top、协议分布 |
| Top 排名 | `/top` | app/domain/peer/dev/port × 多种指标，服务端分页 |
| 会话查询 | `/sessions` | flow 事件 keyset 分页、flow_id/close_reason/来源/VLAN |
| 会话结构 | `/session-structure` | 时长/大小/长连接 + FIN/RST/idle |
| 对端结构 | `/peer-structure` | 对端集中度、方向、地理 |
| DNS 查询 | `/dns` | query/response、状态/延迟/答案/TTL |
| DNS 解析分析 | `/dns-analysis` | 查询/应答率、超时、P50/P95、上游与失败域名 |
| 识别覆盖 | `/identification` | app/domain 识别率、来源、未知 Top、设备覆盖 |
| 策略事件 | `/traffic` | 策略命中/阻断事件，flow 跳转 |
| 策略分析 | `/traffic-intel` | 策略聚合、动作/阶段、flow join 覆盖 |
| 内网设备 | `/devices` | 按内网 IP 的流量排行，进入设备详情 |
| 设备详情 | `/devices/:dev` | 单 IP 的 KPI、趋势、应用/对端 Top、最近会话 |
| 数据质量 | `/quality` | 接入质量、死信、采样与字段可观测性 |

## appdpi 侧配置

UCI：

```sh
uci set appdpi.log.http='http://applog.example:8080/v1/ingest'
uci set appdpi.log.token='change-me-ingest'
uci set appdpi.log.gzip='1'
uci set appdpi.log.spool='/etc/appdpi/state/log-spool'
uci set appdpi.log.spool_max_mb='256'
uci set appdpi.log.ip='60'
uci set appdpi.log.app='60'
uci set appdpi.log.domain='60'
uci set appdpi.log.peer='60'
uci set appdpi.log.flow='1'
uci set appdpi.log.dns='1'
uci commit appdpi && /etc/init.d/appdpi restart
```

命令行对应 `--log-http`、`--log-token`、`--log-gzip`、`--log-spool`、`--log-spool-max-mb`。

注意：

- `https://` 在 appdpi 启动时会报错，必须走内网 HTTP 或由 nginx 终止 TLS。
- `flow`/`dns` 事件量大，先确认采样率（`--log-flow-sample`、`--log-dns-sample`）。
- 查询结果的采样率来自 `meta.sampling`，UI 会显示“采样数据，非全量”。

## Docker Compose 部署

```sh
cp .env.example .env      # 修改数据库密码、ingest token、管理员密码、JWT secret
docker compose -f deploy/docker-compose.yml up -d --build
```

- 80/443 由 nginx 监听；443 首次启动用自签名证书，生产请替换 `deploy/certs/` 下的证书。
- applog 与 PostgreSQL 只在 compose 内网暴露，不映射端口。
- appdpi 指到 `http://<服务器内网IP>:80/v1/ingest`（或 TLS 由 nginx 443 终止，
  但 appdpi 本身仍只发 HTTP）。
- PostgreSQL 数据在 `pgdata` volume；`docker compose down` 不会删数据。

## 数据模型

维度：`devices`、`apps`、`domains`、`interfaces`、`ingest_batches`、`ingest_errors`。

事实（按 UTC 天 RANGE 分区）：

| 表 | 来源 | 默认保留 |
|---|---|---|
| `flow_events` | `flow` 事件 | 30 天 |
| `dns_events` | `dns` 事件 | 30 天 |
| `traffic_events` | `traffic` 策略命中 | 30 天 |
| `snapshots_1m` | `ip/app/domain/peer` 状态快照 | 365 天 |

预聚合：`agg_1m` / `agg_1h` / `agg_1d`，维度 `dev/app/domain/peer/port`。
入库时同一份增量同时写三个粒度，查询按时间范围自动选择（≤2h 用 1m，≤10d 用 1h，更长用 1d）。

### 速率与峰值

appdpi 的 `ip/app/domain/peer` 是**累计计数器**，不是速率。applog 在入库时按
`(sender, kind, 实体)` 取上一条快照，用 `Δbytes / Δt` 算 bps，写入 `rate_*_max`；
Top 的“峰值”就是窗口内 `rate_*_max` 的 max，“均值”由窗口内总字节 / 时长计算。
上一条快照不存在、或 `boot` 变化（重启）时该条只作为新基线，不产生速率。
不要假设 appdpi 有独立峰值字段。

## 可靠性与幂等

- ingest 读完整请求、解析、在**一个事务**里落库；COMMIT 成功才返回 200。
- 数据库不可用返回 503，appdpi 保留 spool 重试，恢复后自动补发。
- 重复投递按幂等键 `ON CONFLICT DO NOTHING`；只有真正插入的记录才推进聚合。
  重复请求返回 200 + `duplicates` 计数。
- 无法解析/时间超过未来 7 天的行写入 `ingest_errors`（死信），不阻塞整批；
  超过保留期的行计为 `expired`，不落库。
- 维护任务每小时建未来分区、删过期分区与聚合；原始分区按天 DROP，不做大 DELETE。
  `agg_1m/1h/1d` 分别保留 7/180/730 天（代码内固定，见 `PurgeOldAggregates`）。

### 可观测

`GET /metrics` 输出 Prometheus 文本格式（不鉴权，仅计数/分区/库大小，无业务明细）：

```text
applog_up 1
applog_db_size_bytes 12345678
applog_ingest_batches_total 42
applog_ingest_errors_total 3
applog_ingest_last_received_timestamp_seconds 1796682553
applog_partitions{table="flow_events"} 31
```

### 备份与恢复

```sh
# 逻辑备份（建议低峰；含分区与预聚合）
pg_dump -Fc "$APPLOG_DSN" -f applog.dump

# 恢复到新库后再切 DSN；不要直接覆盖正在写入的库
createdb applog_restore
pg_restore -d applog_restore applog.dump
APPLOG_DSN='postgres://.../applog_restore' ./applog -no-serve   # 只跑迁移/分区检查
```

恢复后首次启动会补建缺失分区并重新创建管理员（若 users 为空）。

## API

完整契约见 [`docs/api.md`](docs/api.md)。摘要：

```text
POST /v1/ingest                 gzip NDJSON + Bearer
POST /api/v1/auth/login         登录，返回 HMAC token
GET  /api/v1/overview           KPI + 趋势 + Top + 协议分布 + 采样声明
GET  /api/v1/top?dim=&metric=   app/domain/peer/dev/port，服务端分页
GET  /api/v1/sessions           flow_events keyset 分页
GET  /api/v1/dns                DNS keyset 分页
GET  /api/v1/traffic            策略命中事件
GET  /api/v1/devices            设备、能力、采样率
GET  /api/v1/assets             ip 快照设备资产（主机名/MAC/网桥/在线）
GET  /api/v1/quality            接入质量（batch/丢弃/延迟）
GET  /api/v1/admin/status       后台概览（admin）
GET  /api/v1/admin/jobs         全部报表/导出任务（admin）
GET  /api/v1/admin/storage      分区/保留/死信（admin）
POST /api/v1/admin/maintenance  手动维护（admin）
GET  /api/v1/admin/audit        管理操作审计（admin）
GET  /metrics                   Prometheus 文本指标
GET  /healthz                   PG 健康检查
```

## 配置

| 环境变量 | 默认 | 说明 |
|---|---|---|
| `APPLOG_LISTEN` | `:8080` | 监听地址 |
| `APPLOG_DSN` | `postgres://applog@127.0.0.1:5432/applog?sslmode=disable` | PostgreSQL |
| `APPLOG_INGEST_TOKEN` | 空 | Bearer token；空=不校验（仅开发） |
| `APPLOG_ADMIN_USER` / `APPLOG_ADMIN_PASSWORD` | `admin` / `admin` | 管理端登录 |
| `APPLOG_JWT_SECRET` | 随机 | token 签名密钥；不设置则重启失效 |
| `APPLOG_WEB_DIR` | `web/dist` | 前端目录 |
| `APPLOG_EXPORT_DIR` | `data/exports` | 后台导出文件目录 |
| `APPLOG_MAX_BODY_MB` | `64` | ingest 请求体上限 |
| `APPLOG_RETENTION_FLOW_DAYS` | `30` | 事件保留天数 |
| `APPLOG_RETENTION_SNAPSHOT_DAYS` | `365` | 快照保留天数 |

分析能力与边界见 [`docs/ANALYTICS.md`](docs/ANALYTICS.md)，appdpi 字段需求见 [`docs/APPDI-CHANGES.md`](docs/APPDI-CHANGES.md)。

Panalog 对齐清单见 [`docs/PANALOG-GAP.md`](docs/PANALOG-GAP.md)。

性能基线与压测脚本见 [`docs/PERF.md`](docs/PERF.md)（`scripts/loadgen.sh`）。

## 测试

```sh
go test ./...                 # 单元测试；无数据库时集成测试自动跳过
go vet ./...

# 集成测试（独立测试库，测试会 TRUNCATE 自己的表）
createdb applog_test
APPLOG_TEST_DSN='postgres://applog@127.0.0.1:5432/applog_test?sslmode=disable' \
  go test ./internal/store/ -run Integration -v

# 前端
cd web && pnpm build
```

无数据库时 `go test ./...` 的绿只覆盖解析、鉴权、ingest 协议、聚合函数；
分区、幂等、聚合、查询这些必须跑集成测试。

## 验收记录（2026-12-08，本机）

| 项 | 结果 |
|---|---|
| appdpi 真实 NDJSON（gzip）入库 | 有效：17 条真实样例 + 12 条派生第二拍，逐文件 gzip POST，全部入库 |
| 幂等重放 | 再次回放 16 条重复 + 1 条 meta；聚合总量保持不变（dev 14336/14336 字节） |
| appdpi live 抓包 | enp2s0 32 秒、`--report 5`：34 个 batch、141 条快照、201 条会话；`dev` 峰值 2.77 Mbps |
| 断网/恢复 | 先停 applog，appdpi spool 积 1 个文件；启动 applog 后 spool 归零，6 个 batch / 228 条记录全部补发 |
| 30 天 Top P95 | 5.6 ms（合成 3 天粒度 × 31 天 × 120 应用） |
| 7 天会话 P95 | 4.9 ms（合成 50 万条 flow_events，单日分区） |
| 前端 | 登录、总览、Top、会话页在 18080 加载真实数据；采样徽标、服务端分页、详情抽屉可用 |
| 前端 build | `pnpm typecheck` + `pnpm build` 通过，产物 4.21 MB |
| Compose + PG16 + nginx | PostgreSQL 16.15 容器：迁移、gzip 回放、总览查询通过；80/443（自签名）均可达 |

**这些数字的边界**：

- 性能数据是合成本地数据，不是 1000 条/秒的真实峰值；只证明 SQL 走分区裁剪 + 预聚合后
  在该量级远低于 2s/3s，不等于真实网络规模的 P95。
- live 抓包是开发机自身流量（enp2s0），不是 OpenWrt 转发流量；`dns` 记录为 0。
- 未验证：nginx TLS 链路、appdpi 长时间断网后的 spool 上限淘汰、30 天以上分区清理、
  采样率 >1 的端到端、浏览器截图（当前环境无法出帧，只做了 DOM/文本验收）。

## 已知边界（第一轮）

- P2 全部不做：URL 查询/解析、QQ/微信/虚拟身份、终端指纹、图书馆/网贷/缓存、
  PPPoE/RADIUS、账号配额、DPI/策略执行、抓包、路由/QoS、多节点升级。
- `flow` 日志默认关闭。关闭时：会话页为空、端口 Top 为空、协议分布为空，
  但 `ip/app/domain/peer` 快照仍然工作；UI 应提示“flow 未开启”。
- 四类快照都有 Top N 截断（`meta.app_top_n`），全局长尾偏低，不能当全量。
- 采样率 >1 时，条数与字节都是采样后的值，UI 必须标注；不按采样率外推。
- `dns` 按 `qname` 采样，`flow` 按五元组采样；两者不等价，不能混算。
- 冷数据 S3/Parquet、多节点、RBAC 细粒度、告警、报表导出不在本轮。
- appdpi `c0596ca` 的 `Authorization` 头缺少 CRLF，applog 已做兼容剥离；上游未修，详见
  [`docs/appdpi-bug-http-auth.md`](docs/appdpi-bug-http-auth.md)。
- 开发机 PostgreSQL 18 上跑集成测试；Compose 的 PostgreSQL 16.15 已跑通迁移、
  gzip 回放、聚合与总览查询。`go test` 集成用例仍只在 18 上跑过。
- 分区创建是单进程内串行；多 applog 实例同时 DDL 未验证。

## 目录

```text
cmd/applog/           进程入口
internal/config/      环境变量
internal/model/       appdpi 记录解析（缺失≠0）
internal/store/       迁移、分区、ingest、预聚合、查询
internal/ingest/      POST /v1/ingest
internal/api/         管理 API、token、静态前端
internal/store/migrations/*.sql
web/                  pure-admin-thin + Element Plus + ECharts + vxe-table
deploy/               Dockerfile、compose、nginx
scripts/replay.sh     回放真实 NDJSON
tests/fixtures/       appdpi 真实样例 + 派生第二拍 + 契约样例
docs/                 PLAN / api
```
