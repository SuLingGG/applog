# appdpi 数据利用清单

> 2026-12-09 appdpi v2 交付后，本文的部分“不可做/待补”结论已变化；applog 目前尚未消费新字段。最新增量调查见 [APPDI-V2-OPPORTUNITIES.md](APPDI-V2-OPPORTUNITIES.md)。

更新时间：2026-12-09。对应 appdpi `088faad`（traffic canonical body v2、区县地理、策略 hit/end）。字段填充率见 [FIELD-FILL-RATES.md](FIELD-FILL-RATES.md)。

## 1. 本次 appdpi 变动

1. `traffic` 本地文件与 HTTP 共用同一个 canonical body 序列化器，`schema:2`。
2. 新增 `phase`（hit/end）、`hit_ts`、`flow_id`；同一会话 hit/end 可关联。
3. 新增 `rule_desc`、`sched`、`action`、`app_source`、`domain_source`、`src_mac`、`src_host`、`pipe*`、`duration_ms`、双向字节/包、RTT/MSS/重传、`ja3_known`、`tcp_state`、`rulepack` 等字段。
4. `flow`/`dns`/`traffic` 地理字段补 `district`，IPv6 也补区县。
5. `app_name`/`app_name_zh` 使用 canonical 字段名；旧 `appname`/`appcname` 仍兼容。
6. 策略日志随策略开关停止；spool 与 HTTP 可靠投递保持不变。

## 2. applog 当前落地

| appdpi 数据 | 入库 | API | 页面 |
|---|---|---|---|
| traffic canonical 全字段 | `traffic_events` 新增 40+ 列（0011/0012） | `GET /api/v1/traffic` 全量返回，支持 `action`/`phase` 过滤 | `/traffic` 表格与详情 |
| 策略 hit/end、flow_id | `phase`、`hit_ts`、`flow_id` | 行级 | 详情；策略分析可按阶段聚合 |
| 策略动作/规则/模式 | `action`、`rule_desc`、`sched`、`mode` | 行级 + `/traffic/intel` | 策略分析动作构成、规则列 |
| 应用/域名来源 | `app_source`、`domain_source`、`app_category` | 行级 | 详情 |
| 双向流量/质量 | `bytes_*`、`pkts_*`、`duration_ms`、`rtt_us`、`mss`、`retrans_*`、`tcp_state`、`ja3_known` | 行级 | 详情；策略流量磁贴 |
| 通道/优先级/TOS | `pipe*`、`ttl_s`、`pri`、`tos` | 行级 | 详情 |
| 地理区县 | `district`（flow/dns/traffic） | 行级 | 仅会话/DNS/策略详情；区县填充率 1.96%/11.45%，不做聚合，Top 已移除 |
| 策略聚合 | 按策略/设备/动作/应用/地区/阶段 | `/traffic/intel` 新增 `action_rows`、`app_rows`、`region_rows`、`phase_rows`、`total_bytes`、`allow/deny/shape/enforce` | `/traffic-intel` 2×2 分析卡 |
| 数据面健康 | 沿用 ingestion 批次/质量页 | `/quality` | `/quality` |

## 2.1 DNS 解析分析（本次新增）

| 数据 | API | 页面 |
|---|---|---|
| 应答码/查询类型/上游/失败域名 | `GET /api/v1/dns/health` | `/dns-analysis` 解析健康 2×2 |
| 60s 内同设备同域名同类型重复查询 | `GET /api/v1/dns/repeat` | `/dns-analysis` 重复解析 |
| 设备过滤、时间窗口 | 两个接口均支持 `from/to/sender/limit` | 复用 QueryForm |

边界：当前 DNS 日志没有 query→response 时间、TTL、cache_hit，因此页面明确不展示
“DNS 延迟/缓存命中率”；重复解析只作为缓存未命中/重试候选。详见
[LOG-ANALYTICS-AUDIT.md](LOG-ANALYTICS-AUDIT.md)。

## 3. 已知边界

- 历史 traffic 行没有 canonical 字段，`bytes_*`、`rule_desc`、`phase` 为空是正常；新批次才有完整值。
- `live_flows` 是 appdpi 面板实时明细，不在日志外发契约内；applog 会话页仍以 `flow` 事件为准。
- `ja3_known`、`pipe` 等字段目前是行级/详情级，尚未做独立聚合图表；数据已在库内，可直接扩展。
- district 覆盖率取决于 appdpi GeoIP 库；flow 1.96%、DNS 11.45%，只适合详情，不做聚合；无值统一显示“未知”。

## 4. 验证

```sh
cd /home/suling/Workspace/applog
go test ./...
cd web && pnpm typecheck && pnpm build
```

真实数据验证：`/traffic` 能返回 appdpi 新写 canonical 行；`/traffic/intel` 的动作/应用/地区聚合与 `/quality` 批次一致；17 条路由亮暗双主题无横向溢出、暗色无白块、无控制台错误。
