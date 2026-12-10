# 与 Panalog 的功能对齐清单

依据 `../applog-report.md`（Panalog r7p5Free 实机调查）。原则：对齐高频价值，不复刻 48 个页面；
appdpi 没有的数据不伪造。

## 高频功能对齐

| Panalog 功能域 | applog 现状 | 结论 |
|---|---|---|
| 流量概况、上下行/连接数趋势 | 总览 KPI + 趋势 + 协议 treemap + Top | 已对齐 |
| Top 用户/应用/域名/对端/端口/接口 | `/top` 六维度，服务端分页/排序/导出；平均速率、应用分类 | 已对齐 |
| Top 区域/运营商、IP 归属 | Top `country`/`isp` 维度已实现，等待 appdpi 发字段 | 已就绪；字段清单见 `APPDI-CHANGES.md` |
| 接口统计 | Top「接口」维度（flow_events 按 ifname 聚合）；会话支持 ifname 过滤 | 已对齐 MVP |
| 会话日志（五元组/起止/上下行/重传/时延/接口/MAC） | 会话检索 + 详情含 last_seen/end/rtt/clnt/mss/retrans/ifname/mac | 已对齐 |
| DNS 明细（域名/类型/A/RCODE/服务器/MAC） | DNS 检索全字段 | 已对齐 |
| URL 查询（GET/POST/标题/URL） | 无数据源 | appdpi 明确不解析 URL，不做 |
| 阻断/策略日志 | `traffic` 事件 + 策略事件页；真实 appdpi 策略命中已验证 | 已对齐 |
| 导出 | Top/会话/DNS 同步 CSV + 后台导出任务/下载页，单并发限流 | 已对齐 |
| 报表（日/周/月）、告警、邮件/微信 | 定时 Markdown 摘要 + webhook；页面查看 | 基础 P2 已做；邮件/微信未接 |
| 设备/日志源、保留策略、RBAC、数据质量 | 设备/质量页、保留期、admin/viewer | 已对齐基础能力 |
| 设备资产（主机名/MAC/接口/在线） | `/devices` 合并资产列与 `device_assets` 表，消费 ip 快照 | 已补齐 |
| 原始记录查看、协议字典、任务管理、多节点升级 | 未做 | 低价值/产品化后置 |

## appdpi 日志数据利用

`logx.c` 当前按类型声明 `capabilities_by_type`。applog 的落库情况：

| 类型 | 已消费字段 | 缺失/说明 |
|---|---|---|
| `meta` | schema/engine/rulepack/apps/rules/types/intervals/geoip/sampling/capabilities | 全量 |
| `ip` | 流量、包、连接、online/live、hostname、bridge、mac、vlan、vendor、inblacklist、top_app | 资产字段落库 |
| `app` | app_id/name/zh/category/cat_id/flags/flows/conns/bytes/pkts | 全字段 |
| `domain` | domain/app/hits/conns/url_live/bytes/trunc | 全字段 |
| `peer` | dev/peer/app/flows/conns/in/out/last_seen | 全字段 |
| `flow` | 五元组、应用/分类、域名、双向包/字节、总字节、dur、first/last/end、tcp_state、rtt/clnt/mss/retrans/ifname/mac/trunc | 全字段 |
| `dns` | dev/peer/qname/qtype/a/app/category/rcode/mac/trunc | 全字段 |
| `traffic` | time/type/dev/dst/五元组/app/policy/desc/mode | 全字段 |

appdpi **没有发出**、因此 applog 无法消费：账号、NAT、URL、地理/运营商、通用 flow 的策略动作、
威胁情报。需要这些字段时应先改 appdpi 契约，另立任务。

## 字段展示验收

| 字段组 | 现状 | 结论 |
|---|---|---|
| ip 资产（hostname/mac/bridge/vendor/vlan/blacklist/online/live/bps） | 资产页展示 | 用上 |
| app_app_flags | `snapshots_1m` 存储，无产品视图消费 | 仅存储；无面板语义，不伪造用途 |
| app_category / cat_id | Top 分类列、DNS 分类列 | 用上 |
| domain url_live / trunc | 存储；无 URL 页面 | 仅存储；appdpi 不产出 URL 内容 |
| flow 质量字段（rtt/clnt/mss/retrans/ifname/mac） | 会话详情 + 列表/接口维度 | 用上 |
| flow trunc | 存储；未展示 | 仅存储；截断标记当前无处置动作 |
| dns trunc | 存储；未展示 | 仅存储；同上 |
| traffic wall_time | 列表 `time`/详情 | 用上 |
| meta capabilities/types/sampling/intervals | 设备页/采样提示 | 用上 |

## 实机验证

- 本机 `enp2s0` 在线抓包 40 秒：meta/ip/app/domain/peer/flow 入库，真实 MAC/网桥/速率落资产表。
- OpenWrt 网关 `192.168.123.1`（ImmortalWrt 25.12.2 / appdpi 1.0.0）经 UCI 打开日志外发，
  applog 收到 sender `f92cb4469ec4` 的 meta/ip/app/domain/peer/flow/dns，`status=ok`；
  未改防火墙，block.mode 仍为 none。
- pcap 回放补 DNS；真实策略（policy 99 + pcap）触发 traffic，`traffic_events` 有 2 条 dryrun 记录。
- 因此 8 类记录全部由真实 appdpi 路径验证；详见 `REALLINK.md`。

## 待办

1. 报表与告警（Webhook/邮件），按报告列为 P2。
