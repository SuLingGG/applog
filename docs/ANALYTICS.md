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

## 对端流量结构 `/peer-structure`

- 数据：agg 表 `kind='peer'` 的 `flows/bytes_in/bytes_out`。
- 口径：`bytes_in` 是下行（s2c），`bytes_out` 是上行（c2s）；`in_pct` 是下行占比。
  `top1/top5/top10_share` 基于窗口内全部对端总流量；表只展示 Top 50。
- 边界：对端当前只有 IP，没有 ASN/国家/省字段；不能把 IP 当资产或地理结论。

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
