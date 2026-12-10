# appdpi v2 新字段落地后的 applog 板块与判定项（调查 + 实施回执）

> 调查对象：appdpi `c8e8022` 的日志 v2 交付（`schema=2`，additive）
> 交接文档：`/home/suling/Workspace/panabit-appdpi/docs/handoff/applog-field-optimization-delivery.md`
> 字段定义：`/home/suling/Workspace/panabit-appdpi/docs/design/log-records.md`
> applog 基线：2026-12-09 前端 QA 修复后（调查时 22 条路由；实施后曾为 23 条，板块去重后 21 条）
> **实施状态（2026-12-10）**：P0/P1/P2 可落地项已完成并验证；模型/迁移/ingest/API/UI/测试已提交。以下调查与建议保留为设计依据；`1.1`、`1.2`、`4.3` 的“实施前”描述已按实施结果更新，其他章节中“尚未消费/建议”字样属于历史背景。

## 0. 一句话结论

新交付真正解锁了四类能力：**DNS query/response 查询质量**、**flow 生命周期与策略 join**、**应用/域名识别来源**、**速率有效性/对端地理**。
applog 已完成这些字段的落地：`0013_v2_fields.sql`、`records.go`、`ingest.go`、DNS/flow/quality API 与前端看板均已消费；历史 NULL 行只标记为 legacy，不进入新口径分母。
因此当前重点转为**按真实 appdpi 样本校准阈值、观察字段填充率**，而不是继续扩大页面数量。

推荐的最小产品组合：

| 优先级 | 板块 | 形态 | 回答的问题 | 前置 |
|---|---|---|---|---|
| P1 | **DNS 解析质量 2.0** | 升级 `/dns-analysis`、`/dns` | 谁在超时、慢、失败？query/response 是否配对？ | DNS 新字段 + 修正双计数 |
| P1 | **识别覆盖与归因质量** | 新增 `/identification`（或先放 `/quality` 一页） | 标签覆盖多少流量？靠 SNI/Host/DNS 还是未识别？未知流量去哪了？ | flow source 字段 |
| P2 | **会话结束原因与异常断开** | 升级 `/session-structure`、`/sessions` | FIN/RST/idle 各多少？谁在异常断连？ | `close_reason` |
| P2 | **策略命中 × 会话闭环** | 升级 `/traffic-intel`、`/traffic`、`/sessions` | 策略拦了什么会话？join 覆盖多少？dryrun/enforce 是否一致？ | `flow.flow_id` + 真实 v2 traffic 样本 |
| P2 | **字段可观测性与采样覆盖** | 升级 `/quality` | 这个看板的数据能不能信？字段有样本吗？采样多少？ | rate validity、DNS 配对、capabilities 对照 |

**不要为 TTL、TLS、VLAN、ASN、分方向字节、单字段速率各开一个页面。** 这些要么是已有页面的列/筛选，要么覆盖率不足，只能做条件子集或后置。

## 1. 字段落地与消费矩阵（实施前 → 实施后）

### 1.1 消费矩阵

| 新字段组 | model / schema / insert | API / UI | 状态 |
|---|---|---|---|
| DNS `direction/dns_id/query_ts/elapsed_ms/status/answers_count/min_ttl/aaaa/cname/query_size/response_size/tc` | `records.go` + `0013_v2_fields.sql` + `dnsInsertSQL` 已落库 | `/dns` 行级字段/筛选、`/dns/health` 新口径、`/dns/repeat` query-only | **已实现** |
| flow `flow_id/app_source/domain_source/sni/host/tls_version/vlan/close_reason` | `Flow` 结构、`flow_events`、`flowInsertSQL` 已落库 | `/sessions` 筛选/详情、`/session-structure` 结束原因、`/identification` 来源覆盖 | **已实现** |
| ip `rate_1s_valid/rate_60s_valid` | `snapshots_1m` + `device_assets` + ingest/upsert 已落库 | `/devices` 合并资产状态与有效 60s/1s 速率；`/quality` 有效性覆盖 | **已实现** |
| peer `geo_iso/geo_source` 及 `country/province/city/district/isp` | 新增 `peer_geo` 最新态表 + ingest upsert | `/top` 对端维度地理/集中度/方向列 | **已实现** |
| traffic `flow_id/hit_ts/phase/action/...` | 已有 0011/0012 迁移和字段 | `/traffic` 行级过滤 + flow 跳转；`/traffic-intel` join 覆盖卡 | **已实现（等待真实 v2 traffic 样本）** |
| `app_category` | 已是字符串列，但历史值是数字；新契约改为可读名 | `/top`、DNS/策略分类列可能混合旧数字和新中文 | 用 `app_cat_id` 聚合，字符串只展示 |
| `hostname/vendor/asn/app_flags` | applog 仍有旧列/旧 UI | appdpi 已不再声明/输出这些字段 | **不做新板块**；UI 不把缺失当 0 |

### 1.2 三个正确性问题（已修正）

> 以下 A/B/C 描述实施前的问题；修正结果见本节末尾“实施结果”。

#### A. DNS query + response 双发会被现有统计当成两次查询

交接文档明确：query 和 response 各发一条；query 没有 `rcode`，response 才有。
实施前 applog 实现：

- `DNSHealth` 用 `count(*)` 作为总量，用 `COALESCE(rcode,0)=0` 统计 NOERROR（`internal/store/dns_analytics.go:89-96`）。
- `DNSRepeat` 直接对全部 `dns_events` 做 60s lag（`internal/store/dns_analytics.go:215-241`）。
- `DomainIntel` 的 `hits` 也是 `count(*)`，NXDOMAIN 用 `rcode=3` 作分子（`internal/store/domains.go:51-53`）。
- `Overview` 的 DNS KPI 是 `count(*) FROM dns_events`（`internal/store/query.go:473`）。
- `/dns` 当前页成功率把 `rcode` 为 NULL 的 query 行当成成功（`web/src/views/dns/index.vue`）。

结果：一旦新 DNS 行开始入库，总量、成功率、重复率、NXDOMAIN 率、域名关联分母会同时失真。
开发库实测（2026-12-10 02:30 左右的 `applog_dev2` 快照）：`dns_events` 约 9.8 万行，其中 `rcode IS NULL` 约 3.85 万行；现有 health 公式会把 NULL 当 NOERROR。该数字只说明“混合数据已经存在”的风险，不代表精确 query 数；新数据在没有 `direction` 列前无法可靠拆分。

**建议新口径：**

- 查询数：`direction='query'`。
- 应答数：`direction='response' AND status<>'timeout'`。
- 超时数：`status='timeout'`；`elapsed_ms=3000` 是合成值，不进入延迟分位数。
- 成功率拆成：
  - `noerror_rate = noerror / responses`
  - `answer_rate = responses with answers_count>0 / queries`
  - 不要把 timeout 的 0 当 NODATA。
- 逻辑查询：按 `(dns_id, dev, peer, qname, qtype)` 配对；`query_ts` 用于精确对齐；`dns_id` 只有 16 位，不能单独当全局键。
- `/dns/health` 保留旧字段一个版本，新增 `queries/responses/timeouts/pairing_rate` 等字段，前端切到新字段；不要悄悄改变旧字段语义。

#### B. flow QoE 的“缺失”不能当 0

新 flow 契约：

- `rtt_us/clnt_us/mss` 没有样本时**省略**；
- `retrans_c2s/retrans_s2c` 只有在观测到 TCP 载荷后才出现，此时 0 是有效观测；
- traffic 的 QoE 仍是旧 `0=无样本` 语义，不能和 flow 混用。

实施前 `Experience` 的 SQL 对所有 flow 做 `COALESCE(retrans_*,0)` 求和，并拿全部包数作分母（`internal/store/experience.go:77-104`）。UDP/无观测流会以 0 进入分子、包数进入分母，重传率被系统性稀释。新数据落地后需要：

- 重传率分母只取 `proto=6` 且 `retrans_* IS NOT NULL` 的流；
- RTT 只取 `rtt_us IS NOT NULL`（旧数据 `0` 单独标为旧语义）；
- 增加 `retrans_eligible_flows`、`retrans_eligible_pkts`、`rtt_missing`，让页面知道样本量；
- 不要用 traffic 的 QoE 补 flow 的缺失。

#### C. 实施前新字段被静默丢弃，`rejected=0` 不能证明已消费

`model.ParseLine` 使用固定结构体 + `json.Unmarshal`，没有 `DisallowUnknownFields`（`internal/model/records.go:295-394`）。appdpi 新增字段会被直接忽略：

- `ingest_errors` 不增加；
- `/api/v1/quality` 的 `rejected` 仍为 0；
- 交接文档 §6.2 的“rejected=0”只能证明语法/事务成功，**不能证明新字段落库**。

验收应改为：用新 NDJSON 回放后，直接查对应列/字段，比较原始行与 API 输出；同时用 `meta.capabilities_by_type` 做字段覆盖对照。

**实施结果（2026-12-10）**

- DNS：新增 `direction/status/elapsed_ms` 等列；`DNSHealth` 新口径返回 `queries/responses/timeouts/paired/pairing_rate/legacy_rows`；timeout 的 3000ms 不进入 P50/P95；`/dns` 成功率按 response 统计；旧行单独提示。
- QoE：`Experience` 重传分母只取 `proto=6` 且 `retrans_*` 有观测的流；新增 `RetransFlows/RetransPkts`；RTT 缺失单独展示，不再把缺失当 0。
- 字段消费：ingest 显式写入新列；`/quality` 新增 `field_coverage`（字段、声明、填充率、样本数）；v2 集成测试直接断言列值。

### 1.3 历史数据与回放

- 旧 DNS 数据只有 response（旧契约），新数据 query/response 都有；迁移后历史行的 `direction` 为 NULL。
- **不要**按 `rcode IS NULL` 或 `a IS NULL` 自动猜 direction；可能把旧异常 response 误标成 query。更安全的做法是：历史行只做“旧数据”展示，新的 query/response 比率只从字段上线后开始统计。
- 如果开发库已经混入 query 行且需要干净基线，最可靠的是清空/重建 DNS 测试数据后按新 fixture 回放；生产环境则记录字段上线时间，不声称历史比率可比。
- `flow_id` 只在本次会话内稳定，不跨重启；join 必须限定 sender + 时间邻域，不能只按 16 位字符串全局匹配。
- 新字段对历史行是 NULL；UI 必须区分“旧数据无字段 / 有字段但无样本 / 有效 0”，禁止 `COALESCE(...,0)` 后进入均值或成功率。

## 2. 建议新增/升级的板块

### 2.1 P1：DNS 解析质量 2.0（升级 `/dns-analysis` + `/dns`）

这是新字段最直接、最高价值的落点。现有页面自己在提示“没有查询开始时间、应答 TTL 或 cache_hit，所以不展示 DNS 延迟和缓存命中率”（`web/src/views/dnsAnalysis/index.vue:196`）。新契约正好补上了 query_ts/elapsed_ms/min_ttl/status/answers_count，不需要新开一个导航页。

**核心问题**

- 当前 DNS 是否健康：查询量、应答率、超时率、NOERROR/NXDOMAIN/SERVFAIL/REFUSED/NOTIMP 各多少？
- 延迟 p50/p95 是多少？集中在哪个上游、哪个设备、哪些域名？
- 查询和应答是否配对？是否存在只发 query 没有 response、或 response 没有 query？
- 哪些域名是 NOERROR 但 0 答案（NODATA）？哪些应答被截断？TTL 是否异常？

**建议视图**

- KPI：查询数、应答数、超时率、NOERROR 率、空应答率、p50/p95、唯一域名/设备/上游。
- 趋势：查询量 + 超时率 + p95 延迟；可叠加 status 堆叠。
- 上游表：peer、地理、查询数、应答率、超时率、p95、NXDOMAIN/SERVFAIL。
- 失败域名 Top：qname、主要 status、设备数、最后 TTL/answer 数。
- 设备 Top：dev、查询数、超时率、p95、NXDOMAIN 率。
- 配对抽屉：query_ts、response 时间、elapsed、status、answers、TTL、A/AAAA/CNAME。
- 次级卡：TTL 分桶、answers 数分布、TC、AAAA 占比；不要把这些单独开页。

**接口与数据**

- 扩展 `GET /api/v1/dns/health`：新增 `queries/responses/timeouts/paired/pairing_rate/noerror_rate/answer_rate/p50_ms/p95_ms/slow_count/status_rows/upstreams`。
- 扩展 `GET /api/v1/dns`：增加 `direction/status/elapsed_ms/answers_count/min_ttl/a/aaaa/cname` 字段与筛选；默认提供“逻辑查询配对视图”。
- 建议索引：`dns_events(direction, ts)`、`dns_events(peer, ts)`、`dns_events(dev, query_ts)`。
- 注意：DNS 行数会因 query+response 翻倍；30s 去重窗/512 pending 槽会丢失少量 query/response，必须显示配对完整率，不能把引擎容量问题当网络失败。

**验收**

- `queries ≈ responses + timeouts + 窗口边缘未配对`，页面显示配对率。
- p95 不包含 timeout 的 3000ms；NOERROR 不包含 query 行。
- Dashboard DNS KPI 与 DNS 页面的查询数一致；`/domain-intel` 的 hits 也改为 query 计数。

### 2.2 P1：识别覆盖与归因质量（建议新 `/identification`，或先做 `/quality` 子区）

这是新字段带来的**唯一真正的新页面候选**。现有页面都无法回答“标签覆盖多少流量、未知流量是什么”。

**核心问题**

- 应用/域名标签覆盖多少会话/字节？未知流量有多大、去哪里？
- 标签来自 SNI、HTTP Host、DNS、QUIC、URL 还是 IP 映射？
- 哪些设备、端口、对端的覆盖率低？
- SNI/Host/DNS 三种来源是否一致？TLS 版本分布如何？
- 规则库/引擎升级后覆盖有没有改善？

**建议视图**

- KPI：总会话（采样估算）、应用识别率、域名识别率、双未知率、来源种类、规则库版本。
- 来源构成：`app_source` / `domain_source` 堆叠柱/双环，按会话数与字节数切换。
- 来源 × 分类：`app_source × app_cat_id`（用可读分类名），看每种识别通道主要识别什么。
- 未知 Top：`app_source='none'` 或 `domain_source='none'`，按 dport/proto/peer/dev 聚合。这是最有行动价值的部分。
- 设备覆盖：dev、flows、应用覆盖率、域名覆盖率、Top 未知端口。
- TLS 小卡：TLS 1.0/1.1/1.2/1.3 分布，仅对 `tls_version` 有值的流。
- 下钻：来源/未知行 → `/sessions` 过滤；设备 → `/devices/:dev`。

**关系与边界**

- 不重复 `/top`（流量排行）、`/sessions`（明细）、`/domain-intel`（DNS 查询行为）、`/quality`（接入质量）。
- 如果不想增加导航，可以先在 `/quality` 增加“识别覆盖”区；但独立页面更容易承载未知流量 Top 和下钻。
- 使用 flow 事件计算覆盖率；不要用 app/domain 快照替代（快照只含已识别实体，且有 app_top_n 截断）。
- 采样与 `flow_min_bytes` 不是随机过滤；所有比例都要标注“样本内比例”，绝对数按采样率估算。
- flow 无预聚合，长窗口需新增 source 维度预聚合或限制在 24h/7d。

**验收**

- 新 flow 行 `app_source`/`domain_source` 非 NULL 比例 ≥99%（`none` 也是有效值）；低于则先查采集端能力。
- 百分比旁显示采样 N 和 `flow_min_bytes`；未知 Top 能落到端口/对端/设备。

### 2.3 P2：会话结束原因与异常断开（升级 `/session-structure` + `/sessions`）

现有 `/session-structure` 已有“时长/大小/长连接”，缺“怎么结束”。新 `close_reason` 正好补这一层，不需要新页面。

**核心问题**

- FIN/RST/idle 各占多少？RST 率是否异常？
- 哪些应用/设备/对端/端口的 RST 高？
- RST 发生在小流量短会话，还是传输中的大流量会话？
- idle 长会话是否说明保活/老化配置问题？

**建议视图**

- KPI：TCP 会话数、有 close_reason 的比例、FIN/RST/idle 占比、RST 率、RST 会话字节/时长。
- 结束原因趋势与“传输中 RST”Top（RST 且字节/时长较高）。
- RST Top：app/peer/dev/dport。
- idle 长会话 Top；`/sessions` 增加 close_reason 列/筛选、flow_id/tcp_state 详情。
- 与 experience 分离：`/experience` 继续只做 RTT/重传，不把 close_reason 混进体验象限。

**注意**

- 分母只能是有 close_reason 的 TCP 流；UDP/旧数据 NULL 不能当 idle。
- `--log-flow-min-bytes` 会过滤小流，RST 率可能被低估；页面必须显示过滤条件。
- `close_reason` 只有 fin/rst/idle；没有 error/unknown，不要造类别。
- RST ≠ 策略阻断；只有 traffic join 才能讨论策略关联。

### 2.4 P2：策略命中 × 会话闭环（升级 `/traffic-intel` + `/traffic` + `/sessions`，有 gate）

traffic 侧字段已经入库，flow 侧 `flow_id` 是新交付补上的关键键；但当前库的 v2 traffic 样本仍为空，**不要先做空页面**。

**Gate**

- flow `flow_id` 落库；
- 至少 1,000 条 v2 traffic 事件，能测出 join 覆盖率；
- 否则只做 `/traffic` 的“查看会话”链接（有 flow_id 时），不做完整板块。

**核心问题**

- 策略命中对象是什么应用/域名/设备？命中时会话的字节、时长、结束原因？
- deny/shape/allow 的命中能否关联 flow？覆盖率多少？
- dryrun 和 enforce 的命中对象是否一致？
- RST/短会话/大流量中断是否与策略命中相关？

**建议视图**

- KPI：策略事件、v2 占比、可关联 flow 数、join 覆盖率、deny/shape/allow、dryrun、关联会话字节、RST 率。
- 策略 × 应用表：policy/action/mode/app/domain、命中数、join 覆盖、会话字节/时长/RST。
- 未关联命中 Top：按 policy/dst/app；标注“可能是 flow 采样/过滤/旧 schema”，不能当“没有会话”。
- hit/end 按 flow_id 去重，字节优先取 end/flow，不能把 hit+end 相加。
- dryrun vs enforce 对照。
- 下钻：traffic → sessions（flow_id）；sessions 详情显示策略命中。

**注意**

- 同一 flow 可能多次 hit（不同策略/阶段），flow 只有一条；join 后按 flow_id 去重。
- flow 采样 + min_bytes 会让 join 覆盖天然小于 100%；traffic 不采样（需真实链路确认），不能把缺口全当异常。
- `flow_id` 不跨重启稳定；join 限定 sender + 时间邻域。
- 旧 traffic 行 `schema<2` 没有 flow_id；统计时排除或单列。

### 2.5 P2：字段可观测性与采样覆盖（升级 `/quality`）

这是让前四个板块“可被信任”的基础设施，不建议新开页面。现有 `/quality` 只有 batch、死信、滞后、采样率；`capabilities_by_type` 已经入库但页面没用。

**核心视图**

- 覆盖矩阵：sender × type × 关键字段；每格三态：有值 / 无样本 / 旧数据 NULL。
- capability 漂移：声明了但 0% 观测；观测到但未声明。
- DNS 配对率、flow QoE 有效样本率、rate valid 样本率、geo/source 覆盖、traffic v2 样本率。
- 采样率变化标记；趋势分段，不把不同 N 连成一条线。
- 下钻 sender：capabilities JSON、sampling、最近死信。

**为什么重要**

- 交接文档把 capabilities 作为权威；但“声明了”不等于“有样本”，`rejected=0` 也不等于字段被消费。
- 没有这个面板，页面很容易把 `rate_1s_valid=0`、`retrans NULL`、`direction` 缺失误读成真实 0。

### 2.6 后置/不建议单独成页

| 候选 | 建议 |
|---|---|
| 对端地理（`peer.geo_iso/geo_source`） | 升级 `/top` 对端维度：加覆盖率、国家/ISP 列；公网覆盖 ≥50% 才做聚合；ASN 明确不做 |
| 应用分类结构 | 升级 dashboard/`/top`：按 `app_cat_id` 聚合；旧数字/新中文只展示不分组 |
| VLAN/接口 | `/sessions`/`/top` 加列/筛选；access 口通常无 tag，不独立页 |
| 设备 1s 速率/微突发 | 只做设备详情/资产的有效速率徽标；1s 有效样本历史仅 4.69%，不做独立微突发页 |
| TLS 版本 | 并入识别归因页的小卡，不独立页 |
| DNS TTL/answers/AAAA/CNAME 独立页 | 并入 DNS 质量次级卡；描述性强，单独页价值低 |
| DNS cache hit rate | **不可观测**，不做；重复解析只能叫“缓存未命中/重试候选” |
| 对端 ASN/AS org | appdpi 数据源没有，不发送；不做，不写 0 |
| app_flags/加密应用 | 已从 capability 移除；不做 |
| hostname/vendor 设备画像 | appdpi 不再输出；不做，不推断 |
| 区县地图 | flow 1.96%/DNS 11.45%；只做详情，不做聚合 |

## 3. 判定项建议

### 3.1 先统一判定原则

1. **比例类先看分母，再看倍数**：DNS 查询/响应、TCP 流、有 close_reason 的流、有 retrans 观测的流，分母不同，不能混。
2. **阈值优先用自身历史/同组中位数**：固定阈值只用于语义端点（100% 超时、3000ms 超时、RST、TC=1）；其余先跑 7 天只记录不告警。
3. **区分三类空值**：旧数据无字段 / 字段存在但无样本 / 有效 0（例如 retrans=0、answers_count=0 且 status=ok）。
4. **采样与 min_bytes 必须带在判定结果里**：返回 `sampling`、`denominator`、`window`，否则前端无法解释。
5. **不做因果/恶意定性**：未知应用、NXDOMAIN、RST、DNS 扇出都只能描述现象，不能叫“攻击/恶意”，除非未来接威胁情报。

### 3.2 判定清单

| ID | 判定 | 优先级 | 分母/字段 | 建议触发条件 | UI/下钻 | 主要误报与依赖 |
|---|---|---|---|---|---|---|
| J01 | DNS 统计口径哨兵 | P0 | `dns_events` 全部行；`direction` 新列 | 新数据 query/response 同时存在但 `direction` 缺失，或 query 行 rcode 非空等非法组合 | `/quality` 顶部固定条 + `/dns-analysis` | 旧数据无 direction；上线前只能告警不能修 |
| J02 | DNS 超时率 | P0/P1 | `timeout / queries`，按 upstream/dev | `> max(5%, 2×自身 7d p95)` 且 queries≥100；100% 持续 2 桶升级 critical | `/dns-analysis` 上游表 → `/dns?peer=` | timeout 是引擎补发；pending 槽溢出/回放尾部会丢配对；采样按 qname 配对不拆 |
| J03 | DNS 慢解析 | P1 | `p95(elapsed_ms)`，仅 response 且非 timeout | `> max(1000ms, 2×自身基线)` 且样本≥100；不要用 timeout=3000 计算 | DNS 质量页 → 慢域名/上游 | 不同递归/转发的合理基线不同；必须自身历史 |
| J04 | DNS 失败集中 | P1 | NXDOMAIN/SERVFAIL/REFUSED/NOTIMP，分母 responses | NXDOMAIN > max(20%, 2×基线) 且 responses≥100；SERVFAIL/REFUSED > max(5%, 2×) 且 ≥50；NOTIMP 单列不并入失败 | 失败域名 Top → `/dns?qname=` | 查询/应答双计数未修时全部失真；ANY/NOTIMP 不是故障 |
| J05 | DNS 客户端扇出/NXDOMAIN 突发 | P1/P2 | 每 dev 的 query 数、distinct qname、NXDOMAIN distinct qname | distinct qname > max(200, 2×设备中位数) 且 queries≥100；NXDOMAIN 扇出同理；标 info | `/behavior` / `/dns?dev=` | 采样按 qname 会缩水，必须乘采样率；高基数 DNS 可能正常；不叫 DGA |
| J06 | TCP RST 率 | P1 | `rst / close_reason in (fin,rst,idle)`，仅 TCP | > max(10%, 2×同 app/peer 基线) 且 TCP 流≥50；app/peer >50% 持续 2 桶 critical | `/session-structure` → `/sessions?close_reason=rst` | 浏览器取消/视频 seek 等正常 RST；min_bytes 低估小流；缺 close_reason 不算 fin |
| J07 | 重传/QoE 有效样本 | P1 | 仅 `retrans IS NOT NULL` 的 TCP 流；RTT 仅 `rtt_us IS NOT NULL` | 重传率 > max(2%, 2×基线) 且有效包≥500；QoE 缺失率环比 +15pp 且 TCP 流≥200 → info | `/experience` / 设备/应用详情 | 旧 `0=无样本` 与 NULL 混合；UDP 无 QoE；不能用 traffic QoE 补 |
| J08 | 策略命中突发 | P1/P2 | 1 分钟 policy/action 计数；24h 同分钟基线 | `count ≥ max(5, λ+3√λ)` 且 `count ≥ 3λ`；deny 突增 critical，shape/allow warn | `/traffic` → `/traffic-intel` | traffic 可能低频/关闭；policy_id 空归未知；命中不等于实际拦截效果 |
| J09 | 识别来源退化 | P1 | `app_source/domain_source` 分布，flow 为分母 | `none` 比例环比 +10pp 且 n≥100；来源枚举非法/SNI 与 source 不一致 → critical | `/identification` / `/sessions` | `none` 是有效值，NULL 是旧数据；不同端口/客户端 TLS 覆盖差异大；不要用绝对覆盖率告警 |
| J10 | 策略 ↔ flow join 缺口 | P2 | v2 traffic 的 `flow_id` 中能匹配 flow 的比例 | 覆盖率 <80% 或环比下降 10pp → info/warn；先排除 flow 采样/min_bytes/旧 schema | `/traffic-intel` 未关联 Top → `/sessions?flow_id=` | flow 采样/过滤天然缺口；flow_id 不跨重启；同一 flow 多次 hit 要去重 |
| J11 | 速率有效性/新鲜度 | P2 | `rate_1s_valid=1` / `rate_60s_valid=1` 的样本占比；sender 滞后 | 有效样本 <80% 或 sender 滞后 >2 个上报间隔 → info（数据质量，不叫异常） | `/quality` / `/devices` 速率徽标 | 1s 历史仅 4.69%；不能补 0；validity 缺失是能力缺失，不是 0bps |
| J12 | capability 覆盖漂移 | P2 | capabilities 声明 vs 最近窗口实际填充 | 声明但 0% 且 n≥100 → warn；未声明但 >50% 有值 → info | `/quality` 字段矩阵 | 旧数据 NULL 与未声明混淆；字段名动态读取，避免硬编码失效 |

### 3.3 现有异常中心需要先改的四处

- `anomalies.go` 的 `Flows>=10` 不是分母；应按包/样本量/响应数设最小分母。
- `Experience` 的重传率先修正分母（见 1.2B），否则 J07 基线是错的。
- NXDOMAIN 判定改用 response 分母（见 1.2A），否则双计数后比例腰斩。
- `anomalyItem` 增加 `denominator/window/sampling`，severity 增加 `critical`；前端 `kindLabel/displayValue` 改为配置表，避免每加一项改两个 switch。

## 4. 数据与接口改造清单

### 4.1 最小迁移

一次 `ADD COLUMN IF NOT EXISTS`，不要拆成多个迁移文件追 schema 版本：

| 表 | 建议新增列 |
|---|---|
| `dns_events` | `direction text`、`dns_id integer`、`query_ts bigint`、`elapsed_ms integer`、`status text`、`answers_count integer`、`min_ttl integer`、`aaaa text`、`cname text`、`query_size integer`、`response_size integer`、`tc smallint` |
| `flow_events` | `flow_id text`、`app_source text`、`domain_source text`、`sni text`、`host text`、`tls_version integer`、`vlan integer`、`close_reason text` |
| `snapshots_1m` | `rate_1s_valid smallint`、`rate_60s_valid smallint`；peer 地理建议单独建 `peer_geo` 维度表，或按需给快照加 geo 列 |
| `traffic_events` | 已有；补 flow_id 查询路径/索引即可 |
| 索引 | `dns_events(sender,direction,status,ts DESC)`、`dns_events(sender,dev,peer,dns_id,query_ts)`、`flow_events(sender,boot,flow_id)`、`flow_events(proto,ts) WHERE proto=6`、`dns_events(peer,ts DESC)` |

注意：

- `dns_events` **不要给 `(dns_id, dev, peer, qname, qtype)` 建唯一键**：分区表唯一约束必须含 `ts`，且 `dns_id` 会复用/重传被抑制；保留现有幂等键 `(sender,boot,seq,ts)`，配对键只做查询索引。
- `flow_id` 的 join 必须带 `sender` 和时间邻域；建议索引 `(sender,boot,flow_id)`，而不是全表唯一或只按 flow_id 匹配。
- `peer` 的地理字段如果只用于最新态/对端表，`peer_geo(sender,peer,country,province,city,district,isp,geo_iso,geo_source,last_ts)` 比给 `snapshots_1m` 四类共用表加列更干净；若要做历史趋势，再给快照加列或另建聚合。
- `snapshots_1m` 是四类快照共用表，rate validity 按 kind 解释；不要把这些列放进 agg 主键，除非确实要做速率/地理预聚合。
- `tc` 统计要兼容旧列：`COALESCE(tc, trunc, 0)`；否则升级后截断 KPI 会静默归零。
- 可选但建议顺手修：`dns_events.peer`、`traffic_events.dst` 是 NOT NULL，而 `nullStr` 对空串返回 nil；缺字段的记录会让整批事务失败。新字段消费前应把“可选字段写 NULL”或列改为可空，避免毒批/spool 永久重试。

### 4.2 API 面

- `/api/v1/dns`、`/dns/health`、`/dns/repeat`：补新字段/新口径；保留旧字段一版，新增 `queries/responses/timeouts/pairing_rate`。
- `/api/v1/sessions`、`/sessions/structure`：补 `flow_id/close_reason/app_source/domain_source/sni/host/tls_version/vlan`；增加 `flow_id`、`close_reason` 过滤。
- `/api/v1/experience`：补 `retrans_eligible_flows/pkts`、`rtt_missing`、`rtt_legacy_zero`；修正重传分母。
- `/api/v1/identification/coverage`（新）：app/domain 覆盖率、source 分布、未知 Top、设备覆盖；参数 `from/to/sender/dev`。`app_source` 枚举含 `ipmap`，`domain_source` 枚举不含 `ipmap`，两者不能共用枚举。
- `/api/v1/traffic` / `/traffic/intel`：增加 `join_coverage`、`unmatched_rows`、`policy_app_rows`；`/sessions?flow_id=` 用于下钻。
- `/api/v1/quality`：增加 `field_coverage`（sender × type × field 的三态）和 sampling/schema 变化标记。

### 4.3 实现顺序（全部完成）

1. **P0 字段落地 + DNS/QoE 口径修正**：已完成。
2. **DNS 解析质量 2.0** + **/quality 字段覆盖**：已完成。
3. **识别归属页**：新增 `/identification`；当前全站 21 条路由（对端/资产判据已分别并入 `/top`、`/devices`）。
4. **会话结束原因**：`/session-structure` + `/sessions` 已完成。
5. **策略 flow join**：`/traffic-intel` 覆盖卡 + `/traffic` flow 跳转已完成；真实 v2 traffic 样本为空时显示“无样本”，不伪造。
6. **对端地理/VLAN/速率有效性/异常判定**：已完成条件列/筛选与 info 级判定。
7. 验证：v2 集成测试、全路由亮/暗色 23 页、1280/1440/1920、200 行宽表、搜索/侧栏均已执行；证据见 `docs/APPDI-V2-QA.md`。

## 5. 不建议做的“新板块”

- DNS cache hit rate：appdpi 是 DPI，不是 resolver，没有 cache 状态。
- EDNS/DO/upstream/qname_len：新契约明确不发。
- 对端 ASN/AS org：数据源没有，capability 不声明。
- app_flags/加密应用结构：规则包没有 flags。
- hostname/vendor 设备画像：appdpi 已不再输出；不要从 MAC 猜厂商。
- 1 秒微突发独立页：历史有效样本仅 4.69%，新 validity 只解决“是否有样本”，不会让 1s 速率变多。
- 全局 QoE/全量 RTT 页：flow RTT 历史 11.2%，只能做 TCP 子集；`/experience` 已存在，不要新开。
- 区县地图/国家运营商主榜：区县 1.96%/11.45%，公网国家约 35.4%；只做明细或公网条件子集。
- “识别率 100%” KPI：未识别是 DPI 客观边界，应该做“未知流量去向”，不是追求 100%。

## 6. 未验证项与风险（实施后）

- 新字段在真实 appdpi 产线的长期填充率仍需观察；当前开发库是混合历史数据，`/quality` 的 field coverage 只代表当前样本。
- `app_category` 新旧值混合：必须用 `app_cat_id` 聚合；可读字符串只用于展示。
- `flow_id` 跨 sender/重启碰撞概率未实测；join 必须 sender + 时间窗，不能全局按 ID 匹配。
- traffic 是否受 flow 采样影响未在真实链路确认；join 覆盖率只能描述，不能当完整率。
- DNS `dns_id` 16 位 + 5 元组仍可能碰撞；配对结果要允许重复/无法配对，不能强行一一对应。
- 所有阈值都是初始建议（当前为 info/warn 级观察），需先记录 7 天按真实基线校准；不应直接当生产告警。
- 历史 DNS 已混入 query 行且无 direction 时无法无损回填；生产需记录字段上线时间，或从原始 spool 回放重建。

## 7. 证据索引

- 交接文档：`/home/suling/Workspace/panabit-appdpi/docs/handoff/applog-field-optimization-delivery.md`（DNS query/response、flow_id、QoE、采样）。
- 字段定义：`/home/suling/Workspace/panabit-appdpi/docs/design/log-records.md`（DNS §8、flow §7、ip §5、peer §6、caps §14）。
- applog 缺口：`internal/model/records.go` DNS/Flow/IP/Peer 结构；`internal/store/migrations/0001_init.sql`；`internal/store/ingest.go` 的 `flowInsertSQL`/`dnsInsertSQL`。
- DNS 双计数：`internal/store/dns_analytics.go:89-96`、`:215-241`；`internal/store/domains.go:51-53`；`internal/store/query.go:473`。
- QoE 分母：`internal/store/experience.go:77-104`。
- 异常：`internal/api/anomalies.go:37-94`；`internal/store/behavior.go:104`。
- 前端入口：`web/src/router/modules/home.ts`；`web/src/views/dnsAnalysis/index.vue:196`；`web/src/views/dns/index.vue`；`web/src/views/quality/index.vue`。
- 既有字段实测与旧结论：`docs/FIELD-FILL-RATES.md`、`docs/LOG-ANALYTICS-AUDIT.md`、`docs/APPDATA-UTILIZATION.md`。这些文档反映的是**新字段落地前**的状态；实施后的验收见 `docs/APPDI-V2-QA.md` 与 `docs/qa-evidence/2026-12-10-v2/`。

### 7.1 开发库观测（实施后）

2026-12-10 03:30 左右，本机 `applog_dev2`：

- `dns_events` 约 10 万行，其中新 `direction` 行约 1300 条、旧行约 9.5 万条；`/dns/health` 已把旧行计入 `legacy_rows`，不混入新 query/response 率。
- `flow_events` 已包含 `flow_id/app_source/domain_source/sni/host/tls_version/vlan/close_reason`，但历史行多为 NULL；`/identification` 用 `modern_flows` 作新口径分母。
- `snapshots_1m` / `device_assets` 已有 rate validity 列，当前有效样本比例低，`/quality` 直接显示。
- `peer_geo` 已有行，`/top` 对端维度显示地理；未知地理保留空值。
- traffic v2 样本仍为 0，`/traffic-intel` join 卡显示“无样本”而不是 0% 假结论。
