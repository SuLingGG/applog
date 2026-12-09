# appdpi 侧需要新增/调整的字段

> 2026-12-09 appdpi v2 交付后，本文的部分“不可做/待补”结论已变化；applog 目前尚未消费新字段。最新增量调查见 [APPDI-V2-OPPORTUNITIES.md](APPDI-V2-OPPORTUNITIES.md)。

本文是 applog 已经实现或已预留消费能力、但需要 appdpi 侧补充的接口/字段。applog 对缺失字段
一律返回 `null` / 展示“未知”，不推断、不补零；appdpi 补齐后无需改 applog 查询协议。

## 1. 地理 / 运营商（P0，必须）

appdpi 已有 `--geoip` 数据源（qqwry/ip2region）和 `geoip` 配置，但目前只在面板/CLI 使用，
没有进日志。建议给以下记录增加可选字段：

| 类型 | 字段 | 含义 |
|---|---|---|
| `flow` | `country` `province` `city` `isp` `asn` | **peer（目的端）**归属 |
| `dns` | `country` `province` `city` `isp` `asn` | **peer（DNS 服务器）**归属；可选增加 `a_country`/`a_isp` 表示应答地址 |
| `traffic` | `country` `province` `city` `isp` `asn` | **dst** 归属 |
| `peer` | `country` `province` `city` `isp` `asn` | 对端归属（若状态快照也带） |

约定：

- 字段可缺省；缺省不要写 `""` 冒充“未知”，直接不发或发 `null`。
- `country` 用中文或 ISO 均可，applog 原样展示；`province`/`city`/`isp` 原样。
- `asn` 为整数（可选）。
- 私网/保留地址可省略，applog 显示“未知”。
- `meta.capabilities_by_type` 要声明这些字段，applog 用 capabilities 区分“没有”和“零”。

示例：

```json
{"v":1,"t":"flow","seq":42,"ts":1796697000,"sender":"...","boot":1,
 "dev":"192.168.123.100","peer":"8.8.8.8","country":"美国","province":"",
 "city":"","isp":"Google","asn":15169,
 "app_id":0,"domain":"dns.google","bytes_total":1234,"ifname":"eth0"}
```

实现位置建议：`logx` flow/dns/traffic 生产者处调用现有 `geo_lookup`（避免每条重复查库可加
小缓存）；`capabilities_by_type` 同步加入字段名；`LOGX_SLOT` 需要确认加字段后不超长。

applog 已支持：`/api/v1/top?dim=country|isp`、会话/DNS/策略事件返回字段、UI Top 维度
「国家/地区」「运营商」。

## 2. 链路带宽 / 接口元数据（P1，可选）

要计算接口利用率，需要每个 `ifname` 的链路速率：

- `ip` 快照或 `meta` 增加 `ifname`/`link_mbps` 映射；
- 或新增 `meta.interfaces: [{"ifname":"eth0","speed_mbps":1000}]`。

当前 applog 只能展示接口相对流量/峰值，不能算 0–100% 利用率。

## 3. 策略事件完整度（P1，可选）

目前 `traffic` 只在命中“记录日志”规则时产生。若要做完整策略命中分析：

- 所有策略命中都产生 `traffic`，增加 `action`（allow/deny/shape）与 `rule_id`；
- 或保持现状，applog 只分析已命中记录规则的子集，并在 UI 标注。

## 4. 明确不需要

URL/HTTP 标题/账号/NAT/终端指纹/威胁情报不在本期范围；applog 不为其预留假字段。
