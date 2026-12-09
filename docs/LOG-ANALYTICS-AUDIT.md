# 现有日志维度深挖审计

采样时点：2026-12-09 09:xx（本地时区）。窗口：最近 24 小时。
样本来自本机 applog_dev2，sender `f92cb4469ec4`（真实 appdpi，规则包
`20261204.153410`）。所有数字是这次查询的实测值，不是估算。

## 1. 先给结论

现有日志还能做出 **4 个高价值、零 appdpi 改动** 的分析板块：

1. **DNS 解析健康**：NOERROR/NXDOMAIN/NOTIMP、QTYPE、上游 DNS、失败域名。
   已落地在 `/dns-analysis`。
2. **DNS 重复解析/缓存未命中候选**：同设备同域名同类型 60s 内重复查询。
   已落地在 `/dns-analysis`；它不是 cache hit rate。
3. **微突发与速率稳定度**：`snapshots_1m.in_bps_1s` 对 `in_bps_60s` 的峰值比，
   现有页面完全没有用这个维度。
4. **策略影子影响**：`traffic` v2 的 `mode=dryrun + action=deny/shape` 能回答
   “如果真正执行会拦掉多少流量/哪些应用”，目前代码已能入库，但没有专门板块。

现有数据**确实缺**、且值得 appdpi 补字段的地方：

- DNS 没有查询开始时间/TTL/cache_hit/AAAA 应答，**DNS 延迟和缓存命中率现在算不出来**。
- `flow` 没有 `flow_id`，无法和 `traffic` 的 hit/end 精确 join。
- `flow` 的 `rtt_us` 只有 TCP 有值：21.2 万 flow 里 2.35 万条 >0（11.1%），
  DNS/QUIC/UDP 延迟缺席。
- `peer` 快照的 GeoIP 在 appdpi 契约里有，但 applog 的 `snapshots_1m` 没存。
- `ip` 快照的 `hostname/vendor` 当前 15.6 万行里 0 条有值；`vlan` 也是 0。
- `app_flags` 当前全部为 0，`app_category` 落成了数字（如 `4`/`11`），
  应用“加密/可阻断/分类”分析目前没有可用语义。
- DNS 日志只有应答方向，没有“查询发出但无应答”的超时记录。

## 2. 各日志类型的实测覆盖率

### 2.1 快照（24h）

| kind | 行数 | 关键发现 |
|---|---:|---|
| ip | 155,919 | 37 台设备；`in_bps_1s/60s` 有 156,175 行，微突发数据充足 |
| app | 40,191 | 18 台设备、45 个 app；`app_flags` 全 0 |
| domain | 40,200 | 140 个域名；`url_live=1` 仅 226 行 |
| peer | 40,338 | 136 个对端；`snapshots_1m` 没有 country/isp/asn 列 |

补充：ip 快照 `hostname`、`vendor`、`vlan` 都是 0 行有值；`mac` 143,149 行有值。

### 2.2 flow（24h）

| 指标 | 数值 | 解读 |
|---|---:|---|
| flow 总数 | 212,460 | 量足够做 QoE/对端/域名 |
| `rtt_us>0` | 23,539（11.1%） | 只有 TCP 有 RTT；UDP/QUIC/DNS 没有 |
| 有重传 | 19,887（9.4%） | TCP 重传分析可用 |
| `domain<>''` | 65,940（31.0%） | 域名覆盖偏低，SNI/Host 未进 flow |
| `dport=53` | 51,365 | DNS 传输流很多，但 RTT 全 0，不能当 DNS 延迟 |

### 2.3 DNS（24h）

| 指标 | 数值 |
|---|---:|
| 查询/应答 | 6,862 |
| 唯一域名 | 1,336 |
| 设备 | 12 |
| 上游 DNS | 18 |
| NOERROR | 6,051（88.2%） |
| NXDOMAIN | 222（3.2%） |
| NOTIMP（rcode=4） | 589（8.6%） |
| ANY（qtype=255） | 589（8.6%） |
| truncated | 0 |
| 60s 内重复查询 | 1,272（18.5%） |

NOTIMP 几乎全部集中在 `qtype=255` 的 ANY 查询；当前 DNS 页只按“成功/失败”
两分，会把这类协议不支持误当成普通 NXDOMAIN 之外的“失败”，不够可解释。

### 2.4 traffic（24h）

5,328 条来自旧 appdpi 版本的历史事件：`phase/action/flow_id/rule_desc/bytes_*`
均为空。新 sender 的 capabilities 已经是 v2，但升级后没有新的策略命中事件，
所以 v2 字段的线上样本仍为 0。这一点在评估“策略影子影响”时必须写清楚。

## 3. 现有页面能做什么、缺什么

| 现有板块 | 已经覆盖 | 仍然欠缺 |
|---|---|---|
| 总览 | 总量、趋势、协议、Top 应用/域名、策略命中 pill | 应用分类/加密占比、微突发、方向异常 |
| Top 排名 | app/domain/peer/dev/port/ifname/country/district/isp | 对端 ASN/AS、域名 base domain、失败维度 |
| 会话 | 五元组、方向字节、RTT/重传/域名 | flow_id、close_reason、TTFB/TLS 握手、DNS 关联 |
| DNS 查询 | 逐条查询、当前页类型/成功率 | 窗口级健康、上游质量、重复解析、AAAA/延迟/缓存 |
| 域名情报 | 新增/上升/下降、NXDOMAIN、DNS→flow | 基础域名聚合、失败原因、DGA/熵、首次出现时间 |
| 网络体验 | RTT p95 × 重传率象限、按 app/ifname/domain | 方向、应用分类、慢请求 Top、无 RTT 分母说明 |
| 策略分析 | 命中/流量/动作/dryrun、策略/设备/应用/地区 | 影子影响、规则生命周期、策略→flow |
| 策略事件 | v2 字段详情、action/phase/flow_id 过滤 | 历史 v2 数据未产生；无 hit/end 关联视图 |
| 设备行为 | 新设备、fan-out、IP/MAC 冲突 | 并发基线、微突发、在线/离线抖动 |
| 设备资产 | IP/MAC/接口/在线/流量 | hostname/vendor/VLAN/WiFi 全是空 |
| 异常中心 | NXDOMAIN、fan-out 等 | DNS 失败洪泛、微突发、策略影子 |

## 4. 新分析板块（按数据可得性排序）

### P0：现有数据即可做

**M1 DNS 解析健康**（已落地）
- 范围：查询量、成功率、NXDOMAIN、NOTIMP、QTYPE、上游 DNS、失败域名。
- 价值：定位“设备想连但解析失败”的域名、被 ANY 查询打爆的上游。
- 实测：`/dns-analysis` 已展示 6,882 条、18 个上游、失败 Top `wpad.lan`。

**M2 DNS 重复解析/缓存未命中候选**（已落地）
- 定义：同 `dev+qname+qtype`，60s 内再次出现。
- 实测：18.5% 查询是重复；Top 是 `192.168.123.157` 对字节系域名的 ANY 查询。
- 价值：定位缓存未命中、重试风暴、异常轮询；不能叫缓存命中率。

**M3 微突发与速率稳定度**
- 数据：`snapshots_1m.in_bps_1s`、`in_bps_60s`（ip kind 有 15.6 万行）。
- 指标：`p95(in_bps_1s/in_bps_60s)`、峰值比、持续 >2x 的设备/应用、突发时段。
- 价值：视频会议卡顿、下载抢占、设备异常重传，单看 60s 平均会漏掉。
- 实现：新增 `GET /api/v1/devices/bursts` + 设备页 4 个磁贴；无需 appdpi 改动。

**M4 策略影子影响**
- 数据：traffic v2 `mode=dryrun`，`action=deny/shape`，字节/包/应用/目的/地区。
- 指标：dryrun deny 的“若执行将拦截”字节/事件/设备/应用 Top；dryrun shape 的限速影响。
- 前提：升级后产生新 traffic 事件；当前 24h 只有旧数据，不能拿历史空值算。
- 实现：`traffic/intel` 增加 `dryrun_impact`，页面加一张“影子影响”卡。

**M5 设备并发/在线基线**
- 数据：ip 快照 `conns/online_ms/live`，24h 15.6 万行。
- 指标：每设备 conns p95/峰值、在线时长、掉线次数、夜间/白天基线偏离。
- 价值：发现异常长连接、扫描、IoT 失联；现有设备页只显示当前/累计。

### P1：补少量字段后做

**M6 对端 ASN/ISP 画像**
- 现状：appdpi peer 契约有 country/province/city/isp，但 applog 的 peer 快照没存。
- 先补 applog：`snapshots_1m` 加 geo 列并在 ingest 写入；然后做 ASN/ISP 集中度、
  新对端、跨境/跨网 Top。
- 再补 appdpi：`asn`/`as_org`/`geo_iso`/`geo_source`，便于稳定聚合。

**M7 域名基础域/首见/失败画像**
- 现状：已有域名情报，但按完整 qname 聚合，长尾噪音大。
- 先做 applog 侧 base domain（服务端后缀表，不依赖 appdpi）；加“首次出现 1h”、
  NXDOMAIN Top、失败原因、设备数。
- appdpi 可补 `domain_first_seen`/`domain_category`/`risk_tag`，但非必须。

**M8 应用结构/加密/可阻断**
- 现状：`app_flags` 全 0，`app_category` 是数字；无法回答“多少流量走加密/可阻断应用”。
- appdpi 补：真实 `app_category` 名称或稳定 `app_cat_id` 映射、`app_flags` 位；
  若规则库已有，先修 emitter，不必新增字段。
- applog 补：app 目录页/分类聚合；不需要改 schema。

### P2：需要新增日志字段

**M9 DNS 延迟与缓存**（见 §5）
- 现状：DNS 记录只有应答方向、`time(NULL)` 时间戳，没有 query/response 时间差，
  没有 TTL、cache_hit；flow 的 DNS RTT 全是 0。
- 结论：**当前不能算 DNS 延迟，也不能算缓存命中率**；现在的“重复解析”只是候选。
- 需 appdpi：`elapsed_ms`、`q_ts/r_ts`、`answers`/`aaaa`/`min_ttl`、
  `cache`（仅当能观测缓存层）、`upstream`。

**M10 设备身份/WiFi**
- 现状：hostname/vendor/vlan 0 覆盖；无法做资产画像和 WiFi 质量。
- 需 appdpi：hostname、vendor、vlan、ssid/bssid/rssi/snr/band/channel/tx_rate/rx_rate、
  DHCP lease。先补 ARP/DHCP 和无线状态，收益远大于再做一层图表。

**M11 TCP/QUIC 体验**
- 现状：flow RTT 仅 TCP；QUIC/视频/游戏无延迟。
- 需 appdpi：UDP/QUIC RTT、`ttfb_ms`、`tls_handshake_ms`、`rtt_min/avg/max/var`、
  `retrans_pkts`、`zero_window`、`close_reason`。

**M12 策略→流→DNS 关联**
- 现状：traffic 有 `flow_id`，flow 没有；DNS 没有关联键。
- 需 appdpi：flow 写 `flow_id`；DNS 写 `dns_id`/`flow_id`（如果同一连接）；
  才能回答“某策略拦掉的连接后来 DNS 解析了什么/连了哪里”。

## 5. appdpi 字段建议（摘要）

完整字段表见 [APPDATA-FIELD-PROPOSALS.md](APPDATA-FIELD-PROPOSALS.md)。优先级：

1. **DNS 可观测性**：`elapsed_ms`、`q_ts`/`r_ts`、`direction`/`status`（含超时）、
   `aaaa`、`answers_count`、`min_ttl`、`query_size`/`response_size`、`cache`（可选）、
   `upstream`（可选）。
2. **flow 关联与 L7**：`flow_id`、`app_category`/`app_flags`/`app_source`、
   `domain_source`、`sni`/`host`、`tls_version`、`ja3`/`ja3s`。
3. **设备身份**：hostname、vendor、mac、vlan、WiFi 字段、DHCP lease。
4. **对端**：asn、as_org、geo_iso、geo_source；applog 同时补存 peer geo。
5. **TCP/QUIC QoE**：rtt min/avg/max/var、retrans_pkts、zero_window、
   ttfb_ms、tls_handshake_ms、close_reason。

## 6. 建议落地顺序

1. 已做：DNS 健康 + 重复解析页面。
2. 下一批（不需要 appdpi 改动）：微突发、设备并发基线、peer geo 入库。
3. 再下一批（等 v2 traffic 有真实事件）：策略影子影响、策略→flow 关联。
4. 最后做需要 appdpi 新字段的：DNS 延迟/缓存、设备/WiFi、QUIC QoE。

## 7. 复现查询

```sql
-- DNS 健康
SELECT count(*), count(DISTINCT qname), count(DISTINCT peer),
       count(*) FILTER (WHERE rcode=0),
       count(*) FILTER (WHERE rcode=3),
       count(*) FILTER (WHERE rcode=4)
FROM dns_events WHERE ts >= now()-interval '24 hours';

-- 重复解析
WITH q AS (
  SELECT dev,qname,COALESCE(qtype,0) qtype,ts,
         lag(ts) OVER (PARTITION BY dev,qname,COALESCE(qtype,0) ORDER BY ts) prev_ts
  FROM dns_events WHERE ts >= now()-interval '24 hours'
)
SELECT count(*), count(*) FILTER (WHERE ts-prev_ts <= interval '60 seconds') FROM q;

-- flow 覆盖
SELECT count(*), count(*) FILTER (WHERE rtt_us>0),
       count(*) FILTER (WHERE domain<>''), count(*) FILTER (WHERE dport=53)
FROM flow_events WHERE ts >= now()-interval '24 hours';
```
