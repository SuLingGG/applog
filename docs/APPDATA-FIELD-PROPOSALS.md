# appdpi 新日志字段建议

> 2026-12-09 appdpi v2 交付后，本文的部分“不可做/待补”结论已变化；applog 目前尚未消费新字段。最新增量调查见 [APPDI-V2-OPPORTUNITIES.md](APPDI-V2-OPPORTUNITIES.md)。

目标：补足“看得到现象、解释不了原因”的缺口。原则：**只做 additive**，
`schema` 保持 2；未识别字段收集端必须能忽略；每个新字段同时写进
`meta.capabilities_by_type`，收集端按能力判定“真的没有”还是“真的是 0”。

## 0. 先修现有字段填充率

按 [FIELD-FILL-RATES.md](FIELD-FILL-RATES.md) 的实测，先不要把下面这些“已有字段”
直接做成新板块，它们的真实填充率不够：

| 字段 | 实测 | 处理 |
|---|---:|---|
| ip.hostname / vendor / vlan | 0% | 先修数据源/emitter |
| app.app_flags | 0% | 先修应用元数据 |
| peer.country/isp/asn | applog 未存 | 先补 applog 存储 |
| DNS.aaaa | 未输出 | 先修 emitter |
| traffic v2 | 0 新样本 | 等升级后真实事件 |
| flow.rtt/retrans | 11%/9% | 只能做 TCP 子集，不做全量 |

判定标准：在真实 24h 窗口里，字段有效填充率 **≥50%** 才能成为独立分析对象；
**20%–50%** 只能作为其他板块的特征列/筛选条件，不单独开板块；
**<20%** 只在明细展示。优先做到 ≥80% 再当主字段。

## P0-1 DNS 可观测性

现状：`dns_emit` 只在响应方向写一条，`ts=time(NULL)`；没有查询开始时间，
没有 TTL/cache，`dns_aaaa` 已经解析但完全没写进日志。所以目前：

- **算不出 DNS 延迟**（不知道 query→response 的时间差）
- **算不出缓存命中率**（appdpi 是 DPI，不是 resolver；没有 cache 状态）
- `qtype=28` 的 AAAA 应答地址看不到
- DNS 超时（只发 query 没有 response）完全没有记录

建议字段：

| 字段 | 类型 | 何时有 | 语义 / 用途 |
|---|---|---|---|
| `direction` | string | 每次 | `query` / `response`；允许收集端配对，也允许只开 response |
| `dns_id` | int | 每次 | DNS transaction ID；配合 `dev/peer/qname/qtype` 关联 query/response |
| `query_ts` | int64 | 每次 | 查询包时间，Unix ms；`ts` 仍是本条记录时间 |
| `elapsed_ms` | int | response | query→response 毫秒；DNS 延迟的核心字段 |
| `status` | string | response | `ok`/`nxdomain`/`servfail`/`refused`/`timeout`/`other` |
| `qtype` | int | 已有 | 已有 |
| `rcode` | int | 已有 | 已有；`4=NOTIMP` 有真实样本 |
| `a` | string | 已有 | 已有 IPv4 首答 |
| `aaaa` | string | AAAA 应答 | **新增**；`dns_aaaa` 已解析，当前未输出 |
| `cname` | string | 有 CNAME | 首条 CNAME，解释“为什么 A 是 CDN 地址” |
| `answers_count` | int | response | 应答记录数；判断空应答/多答 |
| `min_ttl` | int | response | 应答最小 TTL（秒）；缓存候选分析的关键 |
| `query_size` | int | 每次 | DNS 报文长度；ANY/EDNS 异常 |
| `response_size` | int | response | 应答报文长度；截断/大应答 |
| `edns` | int | 可选 | 0/1；EDNS 使用 |
| `do` | int | 可选 | DNSSEC DO 位 |
| `tc` | int | 可选 | 截断位（现有 `trunc` 语义可复用） |
| `cache` | string | **仅当可观测** | `hit`/`miss`/`unknown`；若 appdpi 看不到 dnsmasq/unbound 缓存，**不要伪造**，保持 `unknown` 或省略 |
| `upstream` | string | 可选 | 若能看到转发上游，写上游 IP；否则省略 |
| `qname_len` | int | 可选 | 原始长度，配合 96 字节截断判断 |

实现建议：

- 最省事：仍然只发 response，但加 `elapsed_ms`、`aaaa`、`answers_count`、
  `min_ttl`、`query_size/response_size`、`dns_id`。
- 若要测超时：增加 query 事件（`direction=query,status=pending`），
  超时后再补一条 `status=timeout`；否则“没回应的查询”永远不可见。
- `cache` 只有在 appdpi 能看到 dnsmasq/unbound 的缓存层时才有意义；
  看不到就明确 `capabilities` 不含 `cache`，不要用“响应快”猜 cache hit。

## P0-2 flow 关联键与 L7 元数据

现状：`traffic` 有 `flow_id`，`flow` **没有**；策略 hit/end 无法和会话精确 join。
`flow.domain` 覆盖率只有 31%，SNI/Host/URL 没有进 flow。

| 字段 | 类型 | 语义 / 用途 |
|---|---|---|
| `flow_id` | string(16 hex) | **最高优先级**；与 traffic 的 `flow_id` 同值，支持策略↔会话 |
| `app_category` | string | 应用分类名，避免只有 app_id |
| `app_cat_id` | int | 稳定分类 id |
| `app_flags` | int | 加密/可阻断位；应用结构分析 |
| `app_source` | string | `sni`/`host`/`dns`/`quic`/`url`/`ipmap`/`none` |
| `domain_source` | string | 域名来源，不能由 app_source 反推 |
| `sni` | string | TLS SNI |
| `host` | string | HTTP Host |
| `url` | string | 可选/需脱敏；HTTP URL（现有 payload 已有，但体积大） |
| `tls_version` | int | 0x0303/0x0304 等；QUIC/TLS 识别 |
| `ja3` / `ja3s` | string | 可选；客户端/服务端指纹，隐私敏感，按需开启 |
| `server_cn` | string | 证书 CN，可选 |
| `vlan` | int | 与 ip 快照对齐 |

说明：`url`/`ua`/`ja3` 是隐私与体积敏感字段，建议单独开关，默认关闭；
`flow_id`、`app_category/flags/source`、`domain_source`、`sni/host` 体积小、收益大。

## P0-3 设备身份 / 无线状态

现状：`ip` 快照 `hostname`、`vendor`、`vlan` 在 15.6 万行里全是空；
`capabilities` 却宣称有 `hostname`。这会让“设备资产”变成只有 IP/MAC 的列表。

| 字段 | 类型 | 语义 / 用途 |
|---|---|---|
| `hostname` | string | DHCP 租约/邻居表；设备识别 |
| `vendor` | string | OUI 厂商；资产分类 |
| `mac` | string | 已有，继续 |
| `vlan` | int | 已有契约，补真实值 |
| `ssid` | string | 无线 SSID（若网关有无线） |
| `bssid` | string | AP BSSID |
| `rssi_dbm` | int | 信号强度 |
| `snr_db` | int | 信噪比 |
| `band` | string | `2g`/`5g`/`6g` |
| `channel` | int | 信道 |
| `tx_rate_kbps` | int | 协商发送速率 |
| `rx_rate_kbps` | int | 协商接收速率 |
| `dhcp_lease_s` | int | 租约剩余时间；异常短租约/频繁换 IP |

无线字段只在 `capabilities_by_type.ip` 出现时有效；没有无线能力的网关不要填 0。

## P1-1 对端 ASN / 地理

appdpi `peer` 契约已有 country/province/city/isp，**applog 当前没有存**。
先把 applog 的 `snapshots_1m` 和 ingest 补齐，再考虑 appdpi 增加：

| 字段 | 类型 | 用途 |
|---|---|---|
| `asn` | int | AS 号；跨境/跨网/云厂商聚合 |
| `as_org` | string | AS 组织名 |
| `geo_iso` | string | 国家 ISO，稳定聚合 |
| `geo_source` | string | ip2region/geoip2，判断精度 |

## P1-2 应用与域名语义

现状：`app_category` 落成数字（`4`/`11`），`app_flags` 全 0；
无法做“加密应用占比、可阻断应用、分类流量结构”。

- appdpi 侧：确保 `app_category` 输出**可读名称**（或稳定 `app_cat_id` 映射），
  `app_flags` 按 `1=内置/2=加密/4=可阻断` 真实填。
- `domain` 侧新增（可选）：
  - `domain_category` string：CDN/广告/追踪/恶意/DGA 等；
  - `risk_tag` string：规则库的风险标签；
  - `first_seen` int64：该域名首次出现时间（全局），用于“首见域名”。

## P1-3 TCP / QUIC 体验

现状：RTT 只有 TCP 有值；QUIC/视频/游戏无延迟。TCP 也只有单个 `rtt_us`。

| 字段 | 类型 | 用途 |
|---|---|---|
| `rtt_min_us` / `rtt_avg_us` / `rtt_max_us` | int | 抖动/尾延迟 |
| `rtt_var_us` | int | 方差/抖动 |
| `retrans_pkts` | int | 重传包数（现在只有 c2s/s2c 计数） |
| `zero_window` | int | 零窗口次数；接收端瓶颈 |
| `syn_retrans` | int | SYN 重传；连接建立失败 |
| `ttfb_ms` | int | 首字节时间（需 payload 时间） |
| `tls_handshake_ms` | int | TLS 握手时间 |
| `close_reason` | string | `fin`/`rst`/`idle`/`error`；判断异常断开 |

UDP/QUIC RTT 若引擎没有维护，至少给 `first_response_ms`（请求→首响应），
不要用 0 冒充“很快”。

## P2 策略与元信息

| 字段 | 类型 | 用途 |
|---|---|---|
| `policy_name` | string | 策略可读名（现在只有 `rule_desc`/id） |
| `rule_id` | int | 规则唯一 id，跨规则库升级稳定 |
| `match_reason` | string | `app`/`domain`/`ip`/`port`/`schedule`，解释为什么命中 |
| `features` | array | `dns_cache`/`quic_rtt`/`wifi`/`flow_id` 等能力开关 |
| `export_lag_ms` | int | 采集端落后时间，质量页 |
| `queue_drops` | int | 本地/HTTP 队列丢包，质量页 |
| `flow_sampling` | object | 当前流采样率，已在 meta 有，事件补快照 |

## applog 侧需要同步的存储

在 appdpi 发字段之前，applog 可以先补这几处“已有但没落地”的数据：

1. `snapshots_1m` 增加 peer 的 `country/province/city/district/isp/asn/geo_iso`，
   ingest 从 `Peer` 结构写入；否则对端画像永远缺地理。
2. DNS 行增加 `aaaa`/`elapsed_ms`/`answers_count`/`min_ttl`/`direction`/`status`
   的列与 API 字段（先留 nullable，等 appdpi 发）。
3. flow 行增加 `flow_id`/`sni`/`host`/`app_source`/`domain_source`/
   `tls_version`/`close_reason`/QoE 扩展列。
4. 迁移全部使用 `ADD COLUMN IF NOT EXISTS`，不删旧列、不改旧字段语义。

## 兼容性

- 不提升 `schema`，新字段全部 optional；旧收集端忽略即可。
- `meta.capabilities_by_type.<type>` 是唯一真值：没有列出的字段，UI 显示“—”而不是 0。
- `traffic` 的旧字段（`appname/appcname/type/desc`）继续保留。
- `flow_id` 一旦加入 flow，必须与 traffic 的 16 位 hex 完全一致，不能重新生成。
