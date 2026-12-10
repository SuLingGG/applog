# 更新日志

## 2026-12-10

### 新增

- 接入 appdpi v2 日志：DNS query/response、flow 生命周期/识别来源、ip 速率有效性、peer 地理、traffic/flow 关联。
- 新增「识别覆盖」页面，展示 app/domain 识别率、来源构成、未知流量 Top、设备覆盖。
- 新增字段可观测性矩阵（`/quality`）：capabilities 声明 vs 实际填充。
- 新增 DNS 解析质量：查询/应答率、超时、P50/P95、状态/上游、答案数/TTL/TC。
- 会话结构增加 FIN/RST/idle 结束原因；会话查询支持 flow_id/close_reason/VLAN/来源。
- 策略分析增加 traffic ↔ flow 关联覆盖和策略命中明细；策略事件可跳转会话。
- Top 对端维度增加国家/运营商、设备数、窗口占比/下行占比与 Top1/5/10 集中度；Top 增加 VLAN 维度；内网设备合并资产状态/MAC/有效 60s/1s 速率。
- 异常中心增加 DNS 超时/慢解析/上游超时、RST、QoE 缺失、策略/flow join 覆盖判定；异常项带分母/窗口。
- 新增迁移 `0013_v2_fields.sql` 与 v2 字段集成测试。

### 优化

- 移除与 Top 重复的「对端流量结构」、与内网设备重复的「设备资产」导航；判据分别并入 `/top` 对端维度和 `/devices`，全站路由 23 → 21。
- Top 排名改为直接聚合 `flow_events`：应用/域名/对端/设备/端口/接口在窗口内的全部记录参与排名，不再受快照 `app_top_n` 截断；峰值/连接数/采样数无快照时显示“—”。
- 相对时间快捷范围（1h/24h/7d/30d）在每次查询时以点击时刻重新计算；自定义范围保持固定。
- DNS 查询/应答不再重复计数；旧 direction=NULL 行单独标记，不混入新比率。
- QoE 重传率分母只统计有 TCP 观测的流，避免 UDP 稀释。
- 导出 CSV 增加 flow_id/close_reason/来源及 DNS v2 字段。

## v0.2.0（2026-12-08）

首个 MVP 收尾版本。发布说明与已知边界见 [`docs/RELEASE-v0.2.0.md`](docs/RELEASE-v0.2.0.md)。

## 2026-12-08

### 新增

- 新增管理员「系统管理」入口与后台概览、用户与权限、接入与数据源、任务中心四个页面。
- 新增 `/api/v1/admin/status`、`/api/v1/admin/jobs`，仅 admin 可访问。
- 新增后台存储与保留页：分区范围、数据库大小、死信、手动维护。
- 新增后台审计日志页，记录登录、用户变更、报表删除与维护操作。
- 用户管理增加最后一个有效管理员保护与自我禁用保护。
- 报表/导出任务按创建人隔离，admin 可查看全部；viewer 不能删除他人任务。
- 新增后台导出任务与「导出任务」页：Top/会话/DNS 可异步生成 CSV，服务端保存并下载；仍保持单并发导出。
- 设备资产页增加厂商标识；DNS 列表增加应用分类。

- 新增 appdpi NDJSON 日志接入：支持 gzip、Bearer token、逐行解析、按 `(sender, boot, t, seq)` 幂等，事务提交成功后才返回 2xx。
- 新增 PostgreSQL 存储：设备/应用/域名/接口维度表，会话、DNS、策略事件与分钟快照按 UTC 天分区。
- 新增预聚合：按分钟/小时/天写入 `dev/app/domain/peer/port` 维度，查询按时间范围自动选择粒度。
- 新增总览、Top 排名、会话查询、DNS、策略事件、设备与接入质量 API。
- 新增前端总览、Top 排名、会话查询页面，表格服务端分页。
- 新增 Docker Compose 部署：applog + PostgreSQL 16 + nginx（TLS 终止），附自签名证书生成。
- 新增真实 appdpi NDJSON 回放脚本与样例。
- 新增 DNS 查询、策略事件、内网设备、设备详情、数据质量页面。
- 新增按内网 IP 过滤总览、Top 与趋势；数据质量返回最近 20 条入库死信。
- 新增前端设计规范 `docs/DESIGN.md`，统一色彩、间距、卡片、表格、图例与弹窗。

### 优化

- 速率、峰值与均值由相邻 60 秒快照的累计 counters 计算，不依赖引擎侧峰值状态。
- 会话与 DNS 查询使用 keyset 分页，避免深翻 OFFSET。
- 原始事件与快照分区按天整体删除，不做大表 DELETE。
- 前端切换为 Ant Design 风格：`#f0f2f5` 画布 + 白色卡片、圆角标签页、单行顶栏与浅灰表头。
- 顶栏合并 Logo、标签页与全局工具；侧边栏从顶栏下方开始，支持拖拽 200–360px 调宽。
- 筛选区独立成卡，表格卡片四角统一圆角，底部固定统一分页组件。
- 详情弹窗默认占屏幕约一半，支持拖拽和右下角缩放。

### 新增

- Top、会话、DNS 支持服务端 CSV 导出，单实例同时只允许一个导出任务，行数上限分别 10000/100000。
- Top 与设备排名支持按表头服务端排序（`sort`/`order` 参数），不再只排当前页。
- 预设时间范围最多 30 天，自定义日期允许更早区间；30 天区间走天聚合并有集成测试覆盖。
- 基础 RBAC：`users` 表 + bcrypt；admin/viewer 两角色，viewer 只读。
- 登录改为数据库校验并签发带角色的 token；新增改密、用户列表/创建/修改接口（仅 admin）。

### 新增

- `GET /metrics` 输出 Prometheus 文本指标（存活、库大小、ingest 错误数、最近接收时间、分区数）。
- 保留期集成测试覆盖 40 天前 flow 分区 DROP 且快照分区保留；README 补指标与备份/恢复说明。

### 新增

- 增加 30 天/百万级 flow 压测脚本与性能基线：Top 30d p95 2ms、会话 7d p95 1ms、总览 30d p95 9ms；查询计划走分区索引，无全表扫。

### 新增

- 新增设备资产页 `/assets`：消费 ip 快照的 hostname/MAC/网桥/VLAN/在线时长/当前速率/黑名单。
- Top 增加应用分类与平均上下行速率；协议分布改为 treemap（面积=流量占比）。
- 新增 `docs/PANALOG-GAP.md`，逐项记录与 Panalog 的对齐/不可对齐边界。

### 测试

- 真实 appdpi（`c0596ca`）pcap 回放经 nginx 明文反代接入 applog：flow/dns/meta 入库；
  停 applog 产生 spool，恢复后补发并清空；`--log-flow-sample 2` 的采样声明落库。
  TLS 段按确认的 B 方案不做，见 `docs/REALLINK.md`。

### 新增

- Top 增加「接口」维度（按 flow_events.ifname 聚合），会话支持 ifname 过滤，可从接口下钻会话。
- 总览趋势支持「趋势/热力」切换，热力图按天×小时展示流量分布。
- 新增 `docs/PANALOG-GAP.md`，并完成真实 appdpi 的 8 类日志端到端验证（含策略命中 traffic）。

### 新增

- 网络体验页/API：RTT p50/p95、重传率、MSS、缺失 RTT，按应用/接口/域名聚合，气泡散点。
- 域名情报：当前 vs 上一窗口、新增/上升/下降、NXDOMAIN、DNS→flow 5 分钟关联。
- 设备行为：新设备、fan-out、IP↔MAC 冲突、短连接/独立对端。
- 策略分析：按策略/设备聚合命中、dryrun。
- 异常中心：体验/行为/域名启发式异常汇总。
- 地理/ISP：Top country/isp 维度与字段消费；appdpi 需求见 docs/APPDI-CHANGES.md。

### 新增

- 保存视图：按用户保存页面/参数，Top 可一键保存，列表页可打开/删除。
- 定时报表：每 N 小时生成 24h Markdown 摘要，支持 webhook POST；页面查看最近报告与状态。
- `docs/APPDI-CHANGES.md`：地理/运营商、链路带宽、完整策略事件的 appdpi 需求。

### 修复

- 主题/布局设置面板移除，顶栏仅保留亮色、暗色、自动三个主题按钮；主题选择刷新后保持。
- 修复域名情报、设备行为、设备资产、报表、保存视图、导出任务、异常中心等页面表格只显示一行高度的问题。
- 兼容 appdpi `c0596ca` 的 Authorization 头缺少 CRLF 的缺陷，避免启用 token 时 ingest 永久 401、spool 无法排空。
- 应用/域名维度没有分方向字节时显示为“—”，不再用 0 B 冒充。
- 会话 TCP 状态按 appdpi 契约映射（中流/SYN/握手完成/有数据/FIN-RST）。
- 修复标签页重复生成「总览」：首页 fixedTag 与 routerArrays 按 path 去重。
- 修复表格卡片只有上方圆角、分页样式不一致的问题。

### 其他

- 新增 `docs/ADMIN-SCHEDULE.md`，登记后台管理入口、P0/P1 排期与验收标准。
- 增加解析、ingest 协议、鉴权、聚合与查询测试；集成测试覆盖幂等与速率计算。
- 真机 live 抓包与 appdpi spool 断网恢复验证通过；合成数据下 30 天 Top P95 5.6 ms、7 天会话 P95 4.9 ms。
