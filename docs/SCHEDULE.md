# applog 排期表（第一轮收尾 → MVP）

> 依据：`applog-handoff.md` §4/§5、`panabit-appdpi/docs/ops/applog-p0p1-schedule.md`、
> `docs/PLAN.md`。
> 基线日期：2026-12-08。
> 原则：不做 P2；不改 appdpi 契约；每阶段独立 PR，门禁通过才进入下一阶段。

## 0. 基线（M0，已完成）

- ingest：gzip NDJSON、Bearer、`(sender,boot,t,seq)` 幂等、提交成功才 2xx、死信、503 重试。
- 存储：UTC 天分区 + `agg_1m/1h/1d`；累计 counters 算 rate/peak/avg；保留期任务。
- API：总览、Top、会话、DNS、策略、设备、质量。
- 前端：登录、总览、Top、会话；全宽查询布局；侧边栏居中折叠；无 footer。
- 部署：Docker Compose + PostgreSQL 16 + nginx TLS；本机与容器均跑通。
- 验证：真实 appdpi 样例 + live 抓包 + spool 断网恢复；合成 50 万 flow 的 P95 远低于目标。

## 1. 与交接 MVP 的差距

| 交接要求 | 现状 | 差距 |
|---|---|---|
| 总览/Top/趋势/会话 | 已有 | — |
| DNS 检索 | API 已有 | 缺页面 |
| 阻断/策略事件 | API 已有 | 缺页面 |
| 设备详情 | `/devices` 已有 | 缺详情页（应用/对端/趋势） |
| 数据质量页 | `/quality` 已有 | 缺页面（batch/丢弃/延迟/采样） |
| 服务端分页/导出/时间范围 | 分页/时间范围已有 | 缺导出；Top 缺服务端排序 |
| 基础 RBAC/Token | 单管理员 token | 缺只读角色/多用户 |
| 30 天聚合可查 | 后端支持 | 缺 30 天区间入口与验证 |
| 数据质量/接入健康 | API/入库统计已有 | 缺可观测输出（`/metrics`） |
| 真实链路 | 本机 + compose 自测 | 缺 appdpi→nginx(TLS)→applog 的真实设备验证 |

## 2. 排期

| 阶段 | 预计 | 工作 | 交付 / 验收 | 依赖 |
|---|---|---|---|---|
| **S1 查询体验** | 0.5 天 | 去灰边、标题单行化、表格占满高度、侧边栏居中折叠、去 footer | ✅ 已完成：CDP 实测内容区全宽、卡片底边与侧边栏底边对齐、折叠 210↔54px | — |
| **S2 剩余查询页** | 1 天 | DNS 检索、策略/阻断事件、设备详情、数据质量；复用 QueryForm + vxe-table；导航补入口 | 4 页可从真实数据加载；服务端分页/过滤；采样与 flow 关闭时明确提示 | S1 |
| **S3 导出与区间** | 1 天 | Top/会话/DNS 服务端 CSV 导出；Top 服务端排序参数；30 天时间入口；导出限流与上限 | ✅ 已完成：三类 CSV 导出、Top/设备服务端排序、近 30 天入口；导出单并发上限与 30 天天聚合集成测试 | S2 |
| **S4 基础 RBAC** | 0.5 天 | `users` 表 + bcrypt；admin/viewer 两角色；viewer 只读；登录/改密；token 带角色 | ✅ 已完成：DB 登录/改密、admin 用户管理；viewer 查询/导出 200、写接口 403；测试覆盖 401/403 | S2 |
| **S5 可观测与保留期** | 0.5 天 | `/metrics`（ingest 计数、延迟、队列、分区数）；接入质量页数据对齐；保留期 DROP 分区测试；备份/恢复文档 | ✅ 已完成：`/metrics` 可抓取；保留期集成测试删除旧 flow 分区并保留快照；README 补指标/备份恢复 | S2 |
| **S6 性能与负载** | 0.5 天 | 生成 30 天、百万级会话数据；跑 Top/会话/总览 P95；补索引/查询计划；记录基线 | ✅ 已完成：102 万行 flow，Top 30d p95 2ms、会话 7d p95 1ms、总览 30d p95 9ms；计划走分区索引，见 docs/PERF.md | S2/S3 |
| **S7 真实链路** | 0.5 天 | appdpi（开发机或 OpenWrt，只读不改配置优先）→ nginx → applog；断网/恢复；采样 >1 | ✅ 已完成（B 方案）：真实 appdpi pcap + nginx 明文反代，spool 补发/采样标注验证；TLS 按 B 不做，OpenWrt 在线抓包留目标环境 | S5 |
| **S8 收尾发布** | 0.5 天 | 文档/CHANGELOG/AGENTS 配置面同步；版本号；Release note | ✅ 已完成：Release note、CHANGELOG、tag `v0.2.0`；compose config 通过，镜像 build 因外网依赖下载失败留边界 | 全部 |

**合计约 4.5 天**（单人；不含等待设备窗口）。

## 3. 每阶段门禁

```sh
gofmt -l cmd internal
go vet ./...
APPLOG_TEST_DSN=... go test ./...
cd web && pnpm typecheck && pnpm build
```

- 改 ingest/schema/聚合：额外跑 `scripts/replay.sh` 两次，确认 duplicates 增加而总量不变。
- 改前端：用 9222 CDP 打开真实后端，验证页面文本、宽度、分页、折叠；必要时截图。
- 改 Docker/nginx：`compose config` + `build` + `up --wait` + HTTP/HTTPS healthz。
- 每阶段一个 feature 分支 → PR → merge，不直接 push main；CHANGELOG 同步。

## 4. 风险与对策

| 风险 | 对策 |
|---|---|
| OpenWrt 是现网网关，不能影响转发 | 优先只读检查；必须改 appdpi 配置时先备份、限时、改后恢复；不改路由/QoS |
| 采样 >1 的语义被误当全量 | UI 徽标 + API `sampled` + 文档；导出文件名带 `sampled` |
| 真实量级未压测 | S6 用可复现脚本生成数据并记录查询计划；不把合成数字当生产承诺 |
| Top N 截断导致长尾偏低 | `meta.app_top_n` 透出到设备页/质量页；文档说明 |
| 分区 DDL 与多实例 | 当前单实例串行；多实例前先加 advisory lock（后置） |
| RBAC 范围膨胀 | 只做 admin/viewer，不做组织/租户/细粒度权限 |
| P2 需求回流 | 以 handoff §5 的“不做”清单为准，新增需求先写文档再排期 |

## 5. 明确不做 / 后置

- P2 全部：URL 解析、QQ/微信/虚拟身份、终端指纹、图书馆/网贷/缓存、PPPoE/RADIUS、
  账号配额、DPI/策略执行、抓包、路由/QoS、多节点升级。
- 后置：S3/Parquet 冷数据、OpenWrt 同机 lite（SQLite）、TimescaleDB、多节点、
  告警/报表、GeoIP/运营商库关联。
- 不做：把采样条数当全量、缺字段补 0、改 appdpi 日志契约。

## 6. 提交与发布节奏

- 每阶段一个 PR，合并后删除分支；提交信息写“改了什么/为什么/验证了什么”。
- `CHANGELOG.md` 按日期与分类追加；配置面变化同步 README/AGENTS 的“证据边界”表。
- 版本：S8 打 `v0.2.0`；此前保持 `v0.1.x` 语义（按需）。
