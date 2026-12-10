# 日志价值分析

这些页面只消费现有 appdpi 日志，不引入新采集。

## 网络体验 `/experience`

- 数据：flow 的 `rtt_us/clnt_us/mss/retrans_c2s/retrans_s2c/tcp_state`。
- 聚合：按应用/接口/域名；RTT p50/p95、重传率、MSS、缺失 RTT。
- 视图：气泡散点（X=RTT p95，Y=重传率，大小=流数）+ 表格。
- 注意：RTT=0 视为缺失，不参与分位数；重传率分母是包数。

## 域名情报 `/domain-intel`

- 当前窗口 vs 上一等长窗口：新增、上升、下降、平稳。
- NXDOMAIN 比例；DNS→flow：同设备、同应答 IP、5 分钟内出现 flow 的比例。
- 关联是启发式，不解析 payload/URL，不能证明“该域名导致了该连接”。

## 设备行为 `/behavior`

- 新设备：`device_assets.first_seen` 在窗口内。
- fan-out：独立对端数 ≥20 且 > 中位数 3 倍（启发式）。
- IP↔MAC / MAC↔IP 冲突：基于 ip 快照窗口内 distinct。
- 短连接：`dur_ms < 1000`。

## 设备并发基线 `/device-concurrency`

- 数据：ip 快照的 `conns`、`online_ms`、`mac`、`bridge`。
- 口径：`devices` 是窗口内有快照的设备；`active_devices` 是 `conns>0` 的设备；
  全局与单设备 p50/p95 只统计 `conns>0` 的活跃样本，`conns=0` 视为离线/空闲，
  不是缺失；峰值取单设备单样本最大值。
- 用途：判断“多少设备、多少并发”是常态，而不是用峰值代表全天。

## 时间范围与刷新

- 「近 1 小时 / 24 小时 / 7 天 / 30 天」是相对窗口：每次点击查询都以**点击时刻**为
  `to` 重新计算 `from`，连续点击不会复用上一次的固定窗口。
- 「自定义」是绝对窗口：查询时保持用户选择的 `from/to` 不变。
- 时间范围变化会自动触发查询；查询按钮也会重新解析相对窗口，避免页面停留后刷新旧数据。

## Top 排名 `/top`（全量 flow 口径）

- 数据：`flow_events`；指定 `from/to`、`sender`、`dev`、`search` 后，按所选维度
  GROUP BY 后**全部结果**参与排名与服务端分页，不做快照 top-N 截断。
- 维度与筛选：
  - `app`：`app_id<>0`，按 app_id 分组；标签优先 `app_name_zh`，其次 `app_name`，否则显示 ID。
  - `domain`：按 `domain` 分组，空域名排除。
  - `peer`：按 `peer` 分组，空对端排除；可叠加 `peer_geo` 的归属/运营商展示。
  - `dev`：按 `dev` 分组，空设备排除。
  - `port`：按 `dport` 分组；无端口记录的归入“未知”。
  - `ifname`：按 `ifname` 分组；空接口归入“未知”。
  - `country/district/isp/vlan`：按对应 flow 字段分组。
- 指标：总流量=`sum(bytes_total)`，下行=`sum(bytes_s2c)`，上行=`sum(bytes_c2s)`，
  包数=`sum(pkts_c2s+pkts_s2c)`，流数=`count(*)`；平均速率=窗口内字节×8/窗口秒数。
- 快照列：`conns_max/rate_*_max/samples` 只存在于 snapshot 预聚合；flow 全量榜单
  没有这些字段时返回 0，UI 显示“—”，不把缺失当 0。
- 采样：flow 可能按 1/N 采样或受 `flow_min_bytes` 过滤；榜单是日志样本排名，
  不是全网绝对总量。需要绝对量时看总览/设备快照，并标注采样。

## 对端判据（并入 `/top` 对端维度）

- 入口：`/top` 选择“对端”维度；不再单设 `/peer-structure` 页面。
- 数据：`flow_events` 的对端聚合；地理来自 `peer_geo` 最新态。
- 口径：`bytes_in` 是下行（s2c），`bytes_out` 是上行（c2s）；Top 额外展示归属/运营商、
  设备数、窗口占比、下行占比。顶部 KPI 展示对端数、Top1/Top5/Top10 集中度、总流量和
  下行占比（摘要来自 `/api/v1/peers/structure`，不另开页面）。
- 边界：ASN/AS org 数据源不提供；地理缺失显示“—”，不做推断。

## 内网设备 `/devices`（含资产判据）

- 数据：`flow_events` 的设备流量 + `ip` 快照的 `device_assets` 最新态。
- 展示：IP、主机名/MAC（覆盖 ≥20% 才显示）、在线状态标签、VLAN/黑名单（有值才显示）、
  流量与平均速率、当前上下行速率（优先 `rate_60s_valid/rate_1s_valid`，缺失不补 0）。
  原峰值/连接数是快照指标，flow 全量榜单没有对应样本时显示“—”。
- 在线判定（任一成立即在线）：采集端 `live=1`；当前 `conns>0`；`rate_60s_valid=1`
  或 `rate_1s_valid=1` 且对应速率 >0；最近 5 分钟有 `flow_events`（接口返回 `last_flow_ts`）。
  `last_ts` 是资产快照更新时间，超过 5 分钟未更新显示“未知”，不显示“离线”；
  `online_ms` 是累计在线时长，不作为当前在线依据。状态标签 hover 展示判定理由。
- 边界：资产快照可能滞后于流量窗口；在线/速率是快照语义，不能当作窗口内每一秒的状态。
  `live=0` 不直接等同离线，避免采集端迟滞或字段缺失造成整表误判。

## 会话结构 `/session-structure`

- 数据：`flow_events` 的 `dur_ms/bytes_c2s/bytes_s2c/pkts/ifname/app_name/domain`。
- 口径：`dur_ms` 只有约 67% 的流有值；短/长占比以总会话为分母，p50/p95 以
  有时长样本为分母；flow 可能采样。应用/域名是 20%–50% 特征列，只展示，不做
  全局分母。
- 视图：时长/大小分布、长连接 Top；不把单条长连接当异常。

## 策略分析 `/traffic-intel`

- 按 policy/kind/mode 与设备聚合；dryrun 单独计数。
- 只覆盖 appdpi 产生 `traffic` 的命中（目前是记录规则），不是全部策略动作。

## 异常中心 `/anomalies`

汇总上述体验/行为/域名异常，仅展示不持久化；不替代告警平台。

## 地理/ISP

Top `country`/`isp` 维度与字段已就绪；appdpi 需要按 `docs/APPDI-CHANGES.md` 补字段，
缺字段时显示“未知”。

## 明确边界

- 无 URL/账号/NAT/威胁情报。
- 采样 >1 时所有比例是采样估算；页面需结合 `sampling` 提示解读。
- 异常阈值是启发式，需结合真实基线调参。

## appdpi v2 新增分析

### DNS 解析质量 `/dns-analysis` + `/dns`

新契约 query/response 各一条：查询数只统计 `direction=query`；应答/失败率只统计
`direction=response`；timeout 的 `elapsed_ms=3000` 是合成值，不进入延迟分位数。
`direction` 为空的历史行单独计入 `legacy_rows`，不参与新 query/response 比率。
延迟、状态、答案数、最小 TTL、A/AAAA/CNAME、TC 均来自 v2 字段；重复解析仍是
60 秒内同设备/域名/类型的再次 query，不是 cache_hit。

### 识别覆盖 `/identification`

只读 flow 事件，按 `app_source`/`domain_source` 统计覆盖；`none` 是有字段但未识别，
NULL 是旧数据/未采集，两者不能合并。flow 采样和 `flow_min_bytes` 是非随机过滤，
所有绝对值/比例都标注“样本内”，未知 Top 按 proto/dport 下钻。

### 会话结束原因 `/session-structure` + `/sessions`

`close_reason` 只有 fin/rst/idle；分母只算有 close_reason 的 TCP 流。RST 不等于策略
阻断；缺失字段不能当作 idle。`/sessions` 增加 flow_id、close_reason、识别来源、SNI/Host、
TLS/VLAN 字段和 flow_id/close_reason 过滤。

### 策略命中 × 会话 `/traffic-intel` + `/traffic`

v2 traffic 的 `flow_id` 与 flow join；同一 flow 可能多次 hit，必须按 flow_id 去重；
flow 采样/最小字节过滤会让 join 覆盖天然小于 100%，先显示覆盖率，不把缺口当异常。
traffic v2 真实样本不足时页面只显示“暂无 v2 策略事件”。

### 对端地理（`/top` 对端维度）

peer 快照的地理写入 `peer_geo` 最新态；`/top` 对端维度展示国家/省/市/运营商和缺失“—”。
ASN 数据源不提供，不做、不伪造 0。

### 字段可观测性 `/quality`

新增 sender × type × field 的 `field_coverage`：`declared` 来自 capabilities，
`fill_rate` 是最近窗口非 NULL 比例。必须区分旧数据 NULL、无样本和有值 0。

### 判定项（异常中心）

新增 DNS 超时/慢解析/上游超时/NXDOMAIN、TCP RST、QoE 缺失、策略/flow join 覆盖；
所有阈值先按 7 天基线校准，`denominator/window_seconds` 随 item 返回。旧 `retrans` 分母
已改为只统计有 QoE 观测的 TCP 流，避免 UDP 稀释。
