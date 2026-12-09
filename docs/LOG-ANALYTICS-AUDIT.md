# 现有日志维度深挖审计

> 2026-12-09 appdpi v2 交付后，本文的部分“不可做/待补”结论已变化；applog 目前尚未消费新字段。最新增量调查见 [APPDI-V2-OPPORTUNITIES.md](APPDI-V2-OPPORTUNITIES.md)。

采样时点：2026-12-09 09:xx（本地时区），窗口最近 24 小时，真实 appdpi
sender `f92cb4469ec4`（规则包 `20261204.153410`）。数字均为实测。

字段级填充率、口径和排除原因统一放在
[FIELD-FILL-RATES.md](FIELD-FILL-RATES.md)。本文只保留通过填充率筛选的结论。

## 1. 先给结论

按“≥50% 才能做独立分析对象，20%–50% 只能做特征列，<20% 排除”：

**可以独立成板块的只有 3 个：**

1. **DNS 解析健康**：qname/qtype/rcode/peer 均 100%，已落地 `/dns-analysis`。
2. **DNS 重复解析/缓存未命中候选**：dev/qname/qtype/ts 均 100%，已落地。
3. **设备并发基线**：ip 快照 `conns>0` 61.78%、`online_ms>0` 98.84%，可做。

**20%–50% 只能作为其他板块的列/过滤条件，不单独开板块：**

- flow：`app_id` 25.5%、`domain` 31.1%、`mss` 38.3%、`tcp_state` 48.3%、
  `isp` 35.7%、`province` 27.4%、`country` 公网 35.4%
- ip：`top_app` 48.0%、`in_bps_60s` 44.9%
- app：`conns` 49.8%、`d_bytes` 27.4%
- domain：`app_id` 35.2%、`conns` 35.8%
- DNS：`a` 64%（仅 A 查询）、`app_id` 51.7%

用途是会话表/设备表/域名表里的“应用、域名、MSS、TCP 状态、ISP、省份、
公网国家、Top 应用、连接数”等列或筛选条件；不能拿这些字段做全局分母，
也不能因为它们单独开“应用/域名/国家/延迟”主板块。

**仍然排除（<20%）：** 微突发（1s 4.69%）、全局 RTT/重传（11.2%/9.35%）、
区县（flow 1.96%、DNS 11.45%）、flow/DNS MAC、hostname/vendor/vlan、
app_flags、url_live、peer geo（列未存）、traffic v2（当前 0 样本）。

已识别/未识别应用、可解析/不可解析域名是 DPI 的客观边界，不做优化目标；
主板块用 app/domain 快照，flow 的这些字段只做特征列。

## 2. 实测覆盖率（仅列通过筛选的维度）

| 对象 | 实测 | 可用于 |
|---|---:|---|
| DNS 查询/应答 | 7,032 | qname/qtype/rcode/peer 100% |
| DNS NOERROR | 88.4% | 健康总览 |
| DNS NXDOMAIN | 3.2% | 失败域名 |
| DNS NOTIMP（rcode=4） | 8.4% | ANY 查询异常 |
| DNS 60s 重复查询 | 18%+ | 重复解析 |
| flow 总量 | 217,374 | bytes/pkts/ifname 100% |
| flow country | 70.5% 非空，但真实公网国家仅 35.4% | **排除全局聚合**；IANA/局域网占 35%，只能做公网条件子集 |
| flow TCP RTT | 11.22% | 仅 TCP 子集，不做全量 |
| ip 快照 | 159,087 | conns 61.78%、online 98.84%、MAC 91.83% |
| app 快照 | 40,983 | bytes/flows/pkts 98.87%（app 行只含已识别应用） |
| domain 快照 | 40,992 | domain/hits/bytes 99.17% |
| peer 快照 | 41,130 | flows 99.80%、out_bytes 99.80%、in_bytes 77.75% |
| traffic v2 | 5,328 旧事件 | phase/action/flow_id/bytes 全 0，暂不可用 |

## 3. 现有页面能做什么、缺什么

| 现有板块 | 已经覆盖 | 按填充率应排除/暂缓 |
|---|---|---|
| 总览 | 总量、趋势、协议、Top 应用/域名、策略命中 pill | 微突发（4.7%）、应用加密结构（flags 0） |
| Top 排名 | app/domain/peer/dev/port/ifname | 国家/地区、区县、运营商都不进入聚合（真实公网国家仅 35.4%） |
| 会话 | 五元组、方向字节、域名、RTT/重传 | 全局 QoE、flow_id 关联（flow 无此键） |
| DNS 查询 | 逐条查询、当前页类型/成功率 | 延迟/缓存字段不存在 |
| DNS 解析分析 | 窗口级健康、上游、重复解析 | 区县、MAC、trunc |
| 域名情报 | 新增/上升/下降、NXDOMAIN、DNS→flow | app_id/url_live 只适合明细，不做全局 |
| 网络体验 | TCP RTT p95 × 重传象限 | RTT 仅 11%，必须标“TCP 子集” |
| 策略分析 | 命中/流量/动作/dryrun、策略/设备/应用 | 影子影响（v2 0 样本）、地区（district 0） |
| 策略事件 | v2 字段详情与过滤 | 当前无新 v2 事件；历史字段空 |
| 设备行为 | 新设备、fan-out、IP/MAC 冲突 | 并发基线可补；微突发排除 |
| 设备资产 | IP/MAC/接口/在线/流量 | hostname/vendor/VLAN/WiFi 0% |
| 异常中心 | NXDOMAIN、fan-out | DNS 延迟、微突发、策略影子暂缓 |

## 4. 只保留这些新板块

### P0-1 DNS 解析健康（已落地）

- 字段：qname/qtype/rcode/peer（均 100%）。
- 页面：`/dns-analysis`，2×2 表为 rcode/qtype/上游/失败域名。
- 价值：`wpad.lan` 的 NXDOMAIN、ANY 查询的 NOTIMP 都可以直接定位。

### P0-2 DNS 重复解析（已落地）

- 字段：dev/qname/qtype/ts（100%）。
- 指标：同设备+域名+类型 60s 内再次查询，18%+ 重复。
- 定位：缓存未命中/重试候选，不是 cache hit rate。

### P0-3 设备并发基线（可做，未实现）

- 字段：ip 快照 `conns>0` 61.78%、`online_ms>0` 98.84%。
- 指标：每设备 conns p95/峰值、在线时长、离线段；`conns=0` 要区分
  “离线/无连接”，不能当缺失。
- 现成页面：设备行为/设备列表可加 2 个磁贴和 1 张 Top 表。

### 可以独立成板块（≥50%，含条件主字段）

- **对端流量/流数**：peer `flows/out_bytes` 99.8%、`in_bytes` 77.8%；
  可做对端流量/流数 Top；`app_id` 61.5%、`conns` 56.4% 只能做条件列。
- **域名流量**：domain 快照 `domain/hits/bytes` 99.2%，可做主板块。
- **应用流量**：app 快照 `app_id/name` 100%、`bytes/flows/pkts` 98.9%，可做主板块。
- **TCP 体验**：`rtt_us` 11.2% 不过 20%，不能做主板块；`mss`/`tcp_state`
  只能作为 TCP 表里的特征列。

### 20%–50%：只做特征列，不单独开板块

- flow：`app_id`（会话表“应用”列）、`domain`（会话表“域名”列）、
  `mss`（TCP 列）、`tcp_state`（TCP 列/过滤）、`isp`/`province`/公网 `country`
  （明细列），以及 `country` 公网子集。
- ip：`top_app`（设备表列）、`in_bps_60s`（速率样本列）。
- app：`conns`、`d_bytes`（列）。
- domain：`app_id`、`conns`（列）。
- DNS：`a`（A 查询列）、`app_id`（匹配子集列）。

这些字段不能单独开“应用/域名/国家/延迟”主板块，也不能当全量分母。

## 5. 明确排除（<20% 或字段不存在）

| 候选 | 关键字段填充 | 排除原因 |
|---|---:|---|
| 微突发 | in_bps_1s 4.69%；60s 44.92% | 1s 样本太少，不能做微突发 |
| 策略影子影响 | v2 phase/action/flow_id/bytes 0% | 升级后没有新策略事件 |
| 加密/可阻断应用 | app_flags 0% | appdpi 应用元数据未填 flags |
| 对端 ASN/ISP | peer geo 列不存在 | applog 没存，不是 appdpi 没发 |
| 设备身份/无线 | hostname/vendor/vlan 0% | emitter 宣称有但实际为空 |
| 全局 QoE | RTT 11.22%、retrans 9.35% | 低于 20%，不做全量体验板块 |
| 全局域名主板块 | flow.domain 31.12% | 只做特征列；全局用 domain 快照 |
| 全局应用主板块 | flow.app_id 25.50% | 未识别部分是客观边界；只做列，全局用 app 快照 |
| 区县聚合 | flow 1.96%、DNS 11.45% | 只适合详情，不适合统计 |
| DNS 延迟/缓存 | 字段不存在 | 无 query→response 时间/TTL/cache |

## 6. appdpi 字段建议

完整字段表见 [APPDATA-FIELD-PROPOSALS.md](APPDATA-FIELD-PROPOSALS.md)。

优先级不变，但**先修已有字段的填充率，再加新字段**：

1. 先修：hostname/vendor/vlan、app_flags、peer geo 落库、DNS `aaaa`。
2. 再加：DNS `elapsed_ms`/`query_ts`/`status`/`min_ttl`、flow `flow_id`。
3. 最后：设备 WiFi、QUIC/TCP QoE 扩展。

## 7. 下一步

1. 已做：DNS 健康 + 重复解析页面。
2. 下一批只做设备并发基线（conns 61.78% / online 98.84%），不加微突发。
3. 等 v2 traffic 有真实事件后，再评估策略影子影响。
4. 等 appdpi 修完上述字段并实测填充率过半，再开启对应板块。
