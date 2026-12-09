# 日志字段填充率核查

> 2026-12-09 appdpi v2 交付后，本文的部分“不可做/待补”结论已变化；applog 目前尚未消费新字段。最新增量调查见 [APPDI-V2-OPPORTUNITIES.md](APPDI-V2-OPPORTUNITIES.md)。

采样时点：2026-12-09 09:xx（本地时区），窗口最近 24 小时，真实 appdpi
sender `f92cb4469ec4`。所有比例均为本次实测，不是估算。

## 判定口径

- 文本字段：`btrim(col) <> ''` 才算有值。
- 数值字段：`IS NOT NULL` 不算有值；**速率/RTT/重传/流量类必须 `>0`**
  才算“真实观测”，因为 appdpi 会用 `0` 表示没有样本。
- 计数类（`conns`、`hits`、`flows`）也按 `>0` 判断；全 0 的行不能贡献统计。
- 阈值（本次按 20% 采信，但分两层）：
  - **≥50%：可以成为独立分析对象**（主字段/条件主字段）；仍需按语义与覆盖率标注。
  - **20%–50%：只做其他板块的特征列/过滤条件**，不能单独开一个“以它为主”的板块，
    也不能拿它当全量分母。
  - **<20%：排除**，只做明细展示。
- 说明：当前只有一天数据；20%–50% 的字段不删除，是作为表格列、详情字段、
  筛选条件保留，等场景变化后再评估能否升格。

## 1. DNS（7,032 行）

| 字段 | 有效填充 | 比例 | 判定 |
|---|---:|---:|---|
| qname | 7,032 | 100% | 主字段 |
| qtype | 7,032 | 100% | 主字段 |
| rcode | 7,032 | 100% | 主字段 |
| peer（DNS 服务器） | 7,032 | 100% | 主字段 |
| country / isp | 5,061 | 71.97% | 条件字段 |
| province | 3,935 | 55.96% | 条件字段（与 city 同源） |
| a（IPv4 首答） | 4,531 | 64.44% | 条件字段，仅 A 查询 |
| app_id | 3,634 | 51.68% | 条件字段，不作为主维度 |
| district | 805 | 11.45% | **排除** |
| mac | 0 | 0% | **排除** |
| trunc | 0 | 0% | **排除** |

原因：

- `a` 低是因为 **AAAA/NXDOMAIN/ANY 没有 IPv4 首答**；且 appdpi 解析了
  `dns_aaaa` 但 emitter 没输出，所以不能把 `a` 当“应答覆盖率”。
- `district` 只有 IPv6/部分 GeoIP 记录有；DNS 上游聚合不能用区县。
- `mac` 在 DNS 记录里未填；设备 MAC 要从 ip 快照取。
- `app_id` 刚过半，来自域名规则匹配，不是 DNS 主数据；不把 DNS 应用分布
  当全局应用口径。

**保留的 DNS 挖掘**：qtype、rcode、peer、qname、country/isp（带覆盖提示）。
**已排除**：区县、MAC、trunc、DNS 应用分布、DNS 应答地址分布。

## 2. flow（217,374 行）

| 字段 | 有效填充 | 比例 | 判定 |
|---|---:|---:|---|
| bytes_total / pkts | 217,374 | 100% | 主字段 |
| ifname | 217,351 | 99.99% | 主字段 |
| country | 155,290 | 70.49% 非空；真实公网国家 78,038 / 220,319 = **35.42%** | **条件字段**：只能做“公网国家”子集，IANA 74,573、局域网等 2,679 必须排除 |
| dur_ms | 145,084 | 66.75% | 条件字段 |
| app_id | 55,420 | 25.50% | **条件字段**：只做已识别流子集，不做全局分母 |
| domain | 67,655 | 31.12% | **条件字段**：只做已解析域名子集 |
| mss | 83,329 | 38.34% | **条件字段**（TCP 子集 79.4%） |
| tcp_state | 104,947 | 48.28% | **条件字段**（TCP 子集 100%，可做过滤/分组） |
| isp | 77,691 | 35.74% | **条件字段** |
| province | 59,538 | 27.39% | **条件字段** |
| rtt_us | 24,378 | 11.22% | **排除为全局 QoE** |
| retrans | 20,325 | 9.35% | **排除为全局 QoE** |
| district | 4,255 | 1.96% | **排除** |
| mac | 33 | 0.02% | **排除**（用 ip 快照） |

原因与解读：

- **app_id 25.5% 不是缺陷**：已识别/未识别是 DPI 的客观边界。全局应用分析
  应使用 `app` 快照（app 行 app_id 100%），不能拿 flow 的 25.5% 当分母；
  flow 应用分析只能标注“已识别子集”。
- `domain` 31%：只有 DNS/TLS/HTTP 解析到的流才有；不能做“全量域名流量”。
- `rtt/retrans/mss/tcp_state` 只对 TCP 且引擎有采样时才有值。全局 QoE 模块
  会把 89% 的流排除掉，不能做；如果要做，只能标成“TCP 有 RTT 子集”。
- `country` 非空 70.5% 看起来过半，但其中 IANA 74,573 条、局域网/特殊地址 2,679 条，
  真实公网国家只有 78,038/220,319=35.4%。按 20% 口径可以保留，但只能做
  **公网 IP 条件子集**并明确分母。`isp/province` 也超过 20%，降级为条件字段；
  `district` 1.96% 仍排除。
- `mac` 几乎全空，设备资产 MAC 用 ip 快照（91.8%）。

## 3. ip 快照（159,087 行）

| 字段 | 有效填充 | 比例 | 判定 |
|---|---:|---:|---|
| bridge | 159,087 | 100% | 主字段 |
| online_ms >0 | 157,239 | 98.84% | 主字段 |
| mac | 146,092 | 91.83% | 主字段 |
| conns >0 | 98,288 | 61.78% | 条件字段（并发分析可用） |
| top_app >0 | 76,287 | 47.95% | **条件字段** |
| in_bps_60s >0 | 71,468 | 44.92% | **条件字段**（有速率样本的子集） |
| in_bps >0 | 29,348 | 18.45% | **排除** |
| in_bps_1s >0 | 7,464 | 4.69% | **排除**（微突发不可做） |
| hostname | 0 | 0% | **排除** |
| vendor | 0 | 0% | **排除** |
| vlan | 0 | 0% | **排除** |
| d_bytes >0 | 0 | 0% | **排除** |

原因：

- `in_bps_1s` 只有 4.7% 的 ip 快照有正速率；`in_bps_60s` 也只有 44.9%。
  **上一轮建议的“微突发”按新口径必须排除**，否则 95% 样本是 0。
- `hostname/vendor/vlan` 在 appdpi capabilities 里宣称有，但实际全空；
  先修 emitter/数据源，不能做资产画像。
- `conns` 61.8% 可做设备并发基线，但 `conns=0` 有真实离线含义，UI 需区分
  “无连接”和“无样本”；`online_ms` 98.8% 可做在线基线。

## 4. app / domain / peer 快照

### app（40,983 行）

| 字段 | 有效填充 | 比例 | 判定 |
|---|---:|---:|---|
| app_id / app_name / category | 40,983 | 100% | 主字段（app 快照按定义只含已识别应用） |
| bytes / flows / pkts | 40,519 | 98.87% | 主字段 |
| conns | 20,402 | 49.78% | **条件字段** |
| app_flags >0 | 0 | 0% | **排除** |
| d_bytes | 11,218 | 27.37% | **条件字段** |

`app_flags` 全 0，无法做“加密/可阻断应用”分析；`category` 虽然 100%，
但值是数字（`4`/`11`），需要 appdpi 提供可读分类或稳定映射后再做分类结构。

### domain（40,992 行）

| 字段 | 有效填充 | 比例 | 判定 |
|---|---:|---:|---|
| domain | 40,992 | 100% | 主字段 |
| hits / bytes | 40,648 | 99.17% | 主字段 |
| app_id | 14,407 | 35.15% | **条件字段**（已匹配域名子集） |
| conns | 14,679 | 35.81% | **条件字段** |
| url_live=1 | 226 | 0.55% | **排除** |
| trunc=1 | 0 | 0% | **排除** |

### peer（41,130 行）

| 字段 | 有效填充 | 比例 | 判定 |
|---|---:|---:|---|
| flows | 41,046 | 99.80% | 主字段 |
| out_bytes | 41,044 | 99.80% | 主字段 |
| in_bytes | 31,975 | 77.75% | 条件字段 |
| app_id | 25,315 | 61.55% | 条件字段 |
| conns | 23,187 | 56.37% | 条件字段 |
| country/isp/asn | 0（列不存在） | 0% | **排除**（applog 未存 peer geo） |

peer 流量和流数可用；应用维度只能给已识别子集；地理维度当前不可用，
不是 appdpi 没发，而是 applog 的 `snapshots_1m` 没接。

## 5. traffic（5,328 行）

| 字段 | 有效填充 | 比例 | 判定 |
|---|---:|---:|---|
| dst | 5,328 | 100% | 明细可用 |
| country | 4,971 | 93.30% | 条件字段 |
| phase / action / flow_id / rule_desc | 0 | 0% | **排除** |
| bytes_* / app_name / domain / district | 0 | 0% | **排除** |

原因：这 5,328 条是升级前旧事件；新 sender 的 v2 capabilities 已经有了，
但升级后还没有新的策略命中事件。**策略影子影响、hit/end 关联、v2 字节分析
现在都不能做**，等真实 v2 事件产生后再评估。

## 6. 结论：只保留这些字段做挖掘

### 可以作为主字段

- DNS：`qname`、`qtype`、`rcode`、`peer`
- flow：`bytes_total`、`pkts`、`ifname`、`dport/proto`
- ip：`bridge`、`mac`、`online_ms`
- app 快照：`app_id/app_name/category`、`bytes/flows/pkts`
- domain 快照：`domain`、`hits`、`bytes`
- peer 快照：`flows`、`in_bytes/out_bytes`

### 可以成为独立分析对象（≥50%，按语义再用）

- DNS：`qname/qtype/rcode/peer` 100%、`country/isp` 72%、`province/city` 56%
- flow：`bytes_total/pkts/ifname` 100%、`dur_ms` 67%
- ip：`bridge` 100%、`online_ms` 98.8%、`mac` 91.8%、`conns` 61.8%
- app 快照：`app_id/app_name` 100%、`bytes/flows/pkts` 98.9%
- domain 快照：`domain` 100%、`hits/bytes` 99.2%
- peer 快照：`flows/out_bytes` 99.8%、`in_bytes` 77.8%、`app_id` 61.5%、`conns` 56.4%
- traffic：`dst` 100%（仅旧事件明细；v2 字段仍 0）

### 只能做特征列/过滤条件（20%–50%）

- DNS：`a` 64%（仅 A 查询有值）、`app_id` 52%（域名匹配子集）
- flow：`app_id` 25.5%（已识别流列）、`domain` 31.1%（已解析域名列）、
  `mss` 38.3%（TCP 列）、`tcp_state` 48.3%（TCP 列）、`isp` 35.7%（明细列）、
  `province` 27.4%（明细列）、`country` 公网 35.4%（公网子集列）
- ip：`top_app` 48.0%（设备列）、`in_bps_60s` 44.9%（速率样本列）
- app：`conns` 49.8%（列）、`d_bytes` 27.4%（列）
- domain：`app_id` 35.2%（列）、`conns` 35.8%（列）
- traffic：`country` 93%（旧明细列；v2 全部 0）

### 明确排除（<20% 或字段不存在）

- DNS：`district` 11.45%、`mac`、`trunc`
- flow：`rtt_us` 11.2%、`retrans` 9.35%（全局）、`district` 1.96%、`mac` 0.02%
- ip：`in_bps_1s` 4.69%、`in_bps` 18.45%、`hostname/vendor/vlan`、`d_bytes`
- app：`app_flags`
- domain：`url_live` 0.55%、`trunc`
- peer：`country/isp/asn`（列未存）
- traffic：`phase/action/flow_id/rule_desc/bytes_*`（当前 0 样本）

## 7. 已应用的修正

1. `Top 排名` 只保留 app/domain/peer/dev/port/ifname 六个主维度；
   国家/地区、运营商、区县都只做明细/特征列，不进入 Top 主分析。
2. DNS 上游表不再展示区县（11.45%），只展示国家/省/市。
3. `DNS 解析分析` 只使用 qname/qtype/rcode/peer 等 100% 字段；重复解析使用
   dev/qname/qtype/ts（均 100%）。
4. 微突发、策略影子、应用 flags、设备身份/无线、peer ASN、DNS 延迟/缓存
   全部**暂缓**，原因见上表。

## 8. 复现 SQL

```sql
-- flow 关键字段
WITH f AS (SELECT * FROM flow_events WHERE ts >= now()-interval '24 hours')
SELECT count(*),
       count(*) FILTER (WHERE app_id>0) appid,
       count(*) FILTER (WHERE NULLIF(btrim(domain),'') IS NOT NULL) domain,
       count(*) FILTER (WHERE rtt_us>0) rtt,
       count(*) FILTER (WHERE COALESCE(retrans_c2s,0)+COALESCE(retrans_s2c,0)>0) retrans,
       count(*) FILTER (WHERE NULLIF(btrim(country),'') IS NOT NULL) country,
       count(*) FILTER (WHERE NULLIF(btrim(district),'') IS NOT NULL) district
FROM f;

-- ip 速率窗口
WITH s AS (SELECT * FROM snapshots_1m WHERE kind='ip' AND ts >= now()-interval '24 hours')
SELECT count(*),
       count(*) FILTER (WHERE conns>0),
       count(*) FILTER (WHERE in_bps_1s>0),
       count(*) FILTER (WHERE in_bps_60s>0),
       count(*) FILTER (WHERE NULLIF(btrim(hostname),'') IS NOT NULL)
FROM s;
```

## 9. 逐字段解释（保留 + 排除）

### DNS

| 字段 | 实测 | 为什么这个值 | 决定 / 可救回方式 |
|---|---:|---|---|
| `qname` | 100% | DNS 记录必有查询名 | **保留，主字段** |
| `qtype` | 100% | DNS 头部必有 | **保留，主字段** |
| `rcode` | 100% | DNS 头部必有 | **保留，主字段**；NOERROR/NXDOMAIN/NOTIMP |
| `peer` | 100% | 记录必有 DNS 服务器 | **保留，主字段**（上游分布） |
| `country` / `isp` | 71.97% | IPv6/部分 GeoIP 有；其余无 | **条件字段**，上游表可用；必须显示未知 |
| `province` / `city` | 55.96% | 与 country 同源，部分库只到国家 | **条件字段**，只用于展示，不做主排序 |
| `a` | 64.44% | 只有 A 应答有 IPv4 首答；AAAA/NX/ANY 为空 | **特征列**；`qtype=1` 子集 95.3%，可做 A 应答列/条件，不做 DNS 主板块 |
| `app_id` | 51.68% | 只有域名命中应用规则才有 | **条件主字段**；可做匹配子集，不做 DNS 全量主维度 |
| `district` | 11.45% | GeoIP 只对少量 IPv6/记录给到区县 | **排除**；只在明细展示 |
| `mac` | 0% | DNS emitter 没填 MAC | **排除**；设备 MAC 用 ip 快照（91.83%） |
| `trunc` | 0% | 当前没有 96 字节截断样本 | **排除**；等出现再统计 |

### flow

| 字段 | 实测 | 为什么这个值 | 决定 / 可救回方式 |
|---|---:|---|---|
| `bytes_total` / `pkts` | 100% | flow 结算必有 | **保留，主字段** |
| `ifname` | 99.99% | 抓包接口基本都有 | **保留，主字段** |
| `country` | 非空 70.49%，真实公网 35.42% | 非空里 IANA 74,573、局域网/特殊 2,679；这些不是国家 | **排除全局聚合**（已从 Top 移除）；只可做“公网 IP 子集”并标分母 |
| `dur_ms` | 66.75% | 短流/无结束时间的流可能没有 | **条件字段**；只算有持续时间的流 |
| `app_id` | 25.50% | 未识别应用是 DPI 的客观边界（不是 bug） | **特征列**；可放会话表“应用”列，不做全局应用主板块；全局应用用 app 快照 |
| `domain` | 31.12% | 只有 DNS/TLS/HTTP 解析到的流才有；TCP 13.9%、UDP 63.1% | **不作全局维度**；全局域名用 domain 快照（99.17%）；UDP/DNS 子集可单独分析 |
| `rtt_us` | 11.22% | 只有 TCP 且引擎采到 RTT；TCP 内也只有 23.3% | **排除全局 QoE**；只能做“TCP 有 RTT”子集，不能做全量排行 |
| `retrans` | 9.35% | 同上；TCP 内 19.4% | **排除全局**；TCP 子集可做重传分析 |
| `mss` | 38.34% | 只有 TCP 有 MSS；TCP 子集 79.4% | **排除全局**；TCP 子集可做 MSS 统计 |
| `tcp_state` | 48.28% | 只有 TCP 有状态；TCP 子集 100% | **排除全局指标**；可作为 TCP 子集过滤/分组键 |
| `isp` | 35.74% | GeoIP 对私网/部分 IPv4 不填 | **特征列**（明细），不做 Top 主维度 |
| `province` | 27.39% | 同上 | **特征列**（明细） |
| `district` | 1.96% | IPv4 基本不到区县，IPv6 少量 | **排除**；只在明细 |
| `mac` | 0.02% | flow emitter 几乎不填 MAC | **排除**；用 ip 快照 MAC |

### ip 快照

| 字段 | 实测 | 为什么这个值 | 决定 / 可救回方式 |
|---|---:|---|---|
| `bridge` | 100% | 抓包接口必有 | **保留** |
| `online_ms` | 98.84% | 在线设备必有累计在线时长 | **保留** |
| `mac` | 91.83% | 大部分邻居表有 | **保留** |
| `conns` | 61.78% | 离线/空闲设备为 0 | **条件字段**；`conns=0` 要区分“无连接/离线”，不能当缺失；设备并发基线可用 |
| `in_bps_1s` | 4.69% | appdpi 只有极少数快照带 1s 速率正样本 | **排除微突发** |
| `in_bps_60s` | 44.92% | 60s 速率也大量为 0；活跃行内 59.2% | **特征列**；不做速率主板块/微突发 |
| `in_bps` | 18.45% | 旧字段，很多为 0 | **排除** |
| `hostname` | 0% | appdpi 宣称支持但 emitter 没填 | **排除**；先修 emitter |
| `vendor` | 0% | 同上 | **排除** |
| `vlan` | 0% | appdpi 没填 | **排除** |
| `top_app` | 47.95% | 只有有已识别应用的快照才有；活跃且 conns>0 时 62.5% | **排除全局**；应用结构用 app 快照更完整 |
| `d_bytes` | 0% | 快照 delta 字段全 0，未启用 | **排除** |

### app 快照

| 字段 | 实测 | 为什么这个值 | 决定 / 可救回方式 |
|---|---:|---|---|
| `app_id` / `app_name` | 100% | app 快照按定义只输出已识别应用 | **保留**；但这是“已识别应用”口径，不是全网流量 |
| `bytes` / `flows` / `pkts` | 98.87% | 有流量/流/包的应用快照 | **保留，主字段** |
| `app_category` | 100% | 有值但当前是数字（`4`/`11`） | **暂不作为语义字段**；等 appdpi 给分类名或稳定映射 |
| `app_flags` | 0% | 应用元数据未填 flags | **排除**；加密/可阻断结构做不了 |
| `conns` | 49.78% | 只有部分 app 快照带连接数；活跃行 49.1% | **排除** |
| `d_bytes` | 27.37% | delta 字段只部分有 | **排除** |

### domain 快照

| 字段 | 实测 | 为什么这个值 | 决定 / 可救回方式 |
|---|---:|---|---|
| `domain` | 100% | 快照必有 | **保留，主字段** |
| `hits` / `bytes` | 99.17% | 绝大多数域名有命中/字节 | **保留，主字段** |
| `app_id` | 35.15% | 域名未匹配到应用规则 | **排除全局**；只在已匹配域名子集做应用关联 |
| `conns` | 35.81% | 只有部分域名有连接数 | **特征列** |
| `url_live` | 0.55% | 当前几乎没有 live URL 样本 | **排除** |
| `trunc` | 0% | 没有超长域名样本 | **排除** |

### peer 快照

| 字段 | 实测 | 为什么这个值 | 决定 / 可救回方式 |
|---|---:|---|---|
| `flows` | 99.80% | 有流量的对端基本都有流数 | **保留** |
| `out_bytes` | 99.80% | 同上 | **保留** |
| `in_bytes` | 77.75% | 纯上行/无下行对端可能为 0 | **条件字段**；与 out 分开，不合并 |
| `app_id` | 61.55% | 对端只记录流量最大的应用，且部分未识别 | **条件字段**；只做已识别子集 |
| `conns` | 56.37% | 部分对端快照没有连接数 | **条件字段** |
| `country` / `isp` / `asn` | 0%（列不存在） | applog 的 peer 快照没存 geo | **排除**；先补 applog 存储，不是 appdpi 没发 |

### traffic

| 字段 | 实测 | 为什么这个值 | 决定 / 可救回方式 |
|---|---:|---|---|
| `dst` | 100% | 策略事件必有目的 | **明细可用** |
| `country` | 93.30% | 旧事件有部分 GeoIP | **仅明细**；历史 v2 无样本 |
| `phase` / `action` / `flow_id` / `rule_desc` | 0% | 升级后没有新的 v2 策略事件 | **排除**；等真实样本 |
| `bytes_*` / `app_name` / `domain` / `district` | 0% | 同上 | **排除** |
| `type` / `desc` / `mode` / `policy_id` | 旧字段有值 | 旧 appdpi 格式 | 旧策略分析仍可用；不能冒充 v2 |

## 10. 复核后修正的两个结论

1. **微突发**：上一版按“非空”判断是错的。`in_bps_1s` 真正 `>0` 只有 4.69%，
   即使只算有 `in_bytes` 的活跃快照也只有 6.17%。微突发从 P0 删除。
2. **flow country**：非空 70.5% 看起来过线，但 IANA/局域网等占 35%，
   真实公网国家只有 35.4%。从 Top 移除；如需地理分析，只能做公网条件子集。

## 11. 被排除但仍可能“有救”的字段

| 字段 | 全局不可用的原因 | 可救回的子集 |
|---|---|---|
| flow.app_id | 25.5% 未识别 | “已识别流”子集（5.5 万条），只回答已识别应用的问题 |
| flow.domain | 31.1% 未解析 | UDP/DNS 子集 63.1%；全局用 domain 快照 |
| flow.rtt / retrans | 11.2% / 9.35% | TCP 子集；但 TCP 内也只有 23.4%/19.4%，需标分母 |
| flow.mss / tcp_state | 38.3% / 48.3% | TCP 子集 79.4% / 100%，可做 MSS/状态过滤，不做全量 |
| flow.country | 真实公网 35.4% | 公网 IP 条件子集，标覆盖率 |
| DNS.a | 全局 64.4% | `qtype=1` 子集 95.3%，只做 A 应答分析 |
| DNS.app_id | 51.7% | 域名匹配子集，不做 DNS 应用主维度 |
| ip.in_bps_60s | 44.9% | 活跃行 59.2%，只做“有速率样本”的条件分析 |
| ip.top_app | 48.0% | 活跃且有 conns 的 62.5%，但仍不如 app 快照完整 |
| app.conns | 49.8% | 有 flows 的 app 行 49.1%，仍不过半，暂不做 |
| traffic v2 | 当前 0 新样本 | 升级后真实事件产生后再评估 |

结论：按“全量统计”标准，这些字段继续排除；如果问题本身就是“已识别应用/已解析域名/TCP/公网 IP”的子集问题，可以在 UI 里明确写清分母后再用，不能拿它们做全网比例。
