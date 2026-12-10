# applog API 契约（第一轮）

所有 `/api/v1/*` 需要 `Authorization: Bearer <token>`。时间为 RFC3339 或 epoch 秒；
缺省 `from=now-24h`、`to=now`。时间一律按 UTC 处理。

## 认证

### POST /api/v1/auth/login

```json
{"username":"admin","password":"admin"}
```

→ `200 {"token":"...","expires_at":"2026-12-09T00:00:00Z","user":{"username":"admin","role":"admin"}}`
→ `401 {"error":"invalid credentials"}`

### GET /api/v1/auth/me

→ `{"username":"admin","role":"admin"}`

### POST /api/v1/auth/password

```json
{"old_password":"admin","new_password":"newpass123"}
```

→ `200 {"ok":true}`；旧密码错误 `400`。只改当前 token 对应用户。

### 用户管理（仅 admin）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/v1/users` | 用户列表（不含密码 hash） |
| POST | `/api/v1/users` | `{"username","password","role":"admin\|viewer"}` |
| PATCH | `/api/v1/users/{username}` | `{"role","disabled","password"}`，字段可选 |

- viewer 只能查询/导出；users 写接口返回 `403`。
- 最后一个有效 admin 不能被降级或禁用（`409`）；不能禁用当前登录账号（`400`）。
- 首个 admin 由 `APPLOG_ADMIN_USER`/`APPLOG_ADMIN_PASSWORD` 在首次启动时创建；之后改环境变量不会重置已有密码。

## 后台管理（仅 admin）

### GET /api/v1/admin/status

返回概览计数与运行状态：`version`、`uptime_seconds`、`db_size_bytes`、
`ingest{batches,errors,last_received_at,lag_seconds,recent_errors}`、`partitions`、
`senders{total,active}`、`users{total,admins,disabled}`、`reports{total,failed}`、
`export_jobs{total,pending,failed}`、`retention{flow_days,snapshot_days}`。
只读，不包含业务明细和密钥；viewer 返回 `403`。

### GET /api/v1/admin/jobs

返回 `{"reports":[...],"exports":[...]}`，包含所有用户的报表与导出任务；仅 admin。

### GET /api/v1/admin/storage

返回 `db_size_bytes`、`partitions`、`tables[{table,partitions,oldest,newest}]`、
`ingest_errors`、`retention{flow_days,snapshot_days}`。分区日期取自分区名，不扫数据。

### POST /api/v1/admin/maintenance

执行分区补齐、过期分区删除与 30 天前死信清理；单实例互斥，重复请求 `409`。
会写审计 `maintenance`。

### GET /api/v1/admin/audit?action=&limit=

返回 `rows[{id,ts,username,action,target,ip,result,detail}]`，最多 200 条；
记录登录、用户变更、报表创建/删除与维护。不记录密码/token。

## 总览

### GET /api/v1/overview?from=&to=&sender=&dev=

```json
{
  "from": "2026-12-08T00:00:00Z",
  "to": "2026-12-09T00:00:00Z",
  "interval": "hour",
  "sampling": {"flow": 1, "dns": 1, "flow_min_bytes": 0},
  "sampled": false,
  "kpi": {
    "bytes_in": 0, "bytes_out": 0, "bytes_total": 0,
    "pkts": 0, "flows": 0, "sessions": 0, "dns": 0, "traffic": 0,
    "devices": 0, "apps": 0, "domains": 0,
    "peak_in_bps": 0, "peak_out_bps": 0, "avg_in_bps": 0, "avg_out_bps": 0,
    "peak_conns": 0
  },
  "trend": [{"ts": "2026-12-08T00:00:00Z", "bytes_in": 0, "bytes_out": 0, "conns": 0}],
  "top_apps": [{"key": "537", "label": "网易邮箱", "app_id": 537,
                "bytes_in": 194, "bytes_out": 130, "bytes_total": 324,
                "pkts": 0, "flows": 0, "conns_max": 0,
                "rate_in_max": 0, "rate_out_max": 0, "samples": 1}],
  "top_domains": [], "top_peers": [], "top_devs": [],
  "protocols": [{"key": "6", "label": "TCP", "bytes_total": 0}]
}
```

采样：`sampling` 来自 `meta.sampling`；`sampled=true` 时 UI 必须标注“采样数据，非全量”。

## Top 排名

### GET /api/v1/top

参数：

| 参数 | 取值 |
|---|---|
| `dim` | `app` `domain` `peer` `dev` `port` `ifname` `country` `district` `isp` `vlan` |
| `metric` | `bytes`(默认) `bytes_in` `bytes_out` `pkts` `flows` `conns` `rate` |
| `from` `to` `sender` | 同上 |
| `dev` | 内网 IP 精确过滤（设备详情页用） |
| `search` | 名称/IP 模糊过滤 |
| `page` | 1 起，默认 1 |
| `limit` | 默认 20，最大 200 |
| `sort` | `bytes_total` `bytes_in` `bytes_out` `pkts` `flows` `conns_max` `rate_in_max` `rate_out_max` `samples`；缺省按 `metric` |
| `order` | `asc` / `desc`（默认 desc） |

```json
{"total": 136, "page": 1, "limit": 20,
 "rows": [{"key": "654", "label": "苹果App下载", "app_id": 654,
           "app_category": "移动应用",
           "bytes_in": 100000, "bytes_out": 200000, "bytes_total": 300000,
           "pkts": 2, "flows": 1, "conns_max": 0,
           "rate_in_max": 0, "rate_out_max": 0, "samples": 0}]}
```

Top 直接从 `flow_events` 聚合：指定 `from/to` 内所有匹配行都参与 GROUP BY 和排名，
不做快照 `app_top_n`/top-N 截断。应用只收 `app_id<>0`，域名/对端/设备去除空值；
端口/接口包含“未知”分组。`bytes_in`=下行=s2c，`bytes_out`=上行=c2s，所有维度都有；
`conns_max/rate_*_max/samples` 是快照指标，flow 维度没有快照时返回 0，UI 显示“—”。
flow 可能采样，榜单是样本排名而非全网绝对总量。

## 会话

### GET /api/v1/sessions

参数：`from` `to` `sender` `dev` `peer` `domain` `ifname` `app_id` `proto` `sport` `dport`
`min_bytes` `limit`(默认 50) `cursor`（上一页返回的 `next_cursor`）。

```json
{"rows": [{"id": 1, "ts": "2026-12-08T06:29:13Z", "end_ts": 1796682553,
           "dev": "192.168.1.101", "peer": "220.181.12.1", "ipver": 4,
           "proto": 6, "sport": 50001, "dport": 80,
           "app_id": 537, "app_name": "163shandianyou", "app_name_zh": "网易邮箱",
           "app_category": "1", "domain": "mail.126.com",
           "pkts_c2s": 1, "pkts_s2c": 1, "bytes_c2s": 130, "bytes_s2c": 194,
           "bytes_total": 324, "dur_ms": 3000,
           "first_seen_ms": 1001000, "last_seen_ms": 1004000,
           "tcp_state": 3, "rtt_us": 0, "clnt_us": 0, "mss": 0,
           "retrans_c2s": 0, "retrans_s2c": 0, "ifname": "", "mac": "",
           "sender": "a1d23ca8e06b"}],
 "next_cursor": "", "has_more": false}
```

keyset 分页：`next_cursor` 是不透明字符串，原样回传即可。

`GET /api/v1/sessions/structure` 参数 `from to sender limit`：
返回会话总数、`dur_known/short_1s/long_60s/p50/p95`、`bytes_up/bytes_down/pkts`、
`duration_rows`、`size_rows` 与 `longest`（长连接 Top）。`dur_ms` 只有约 67%
的流有值，短/长占比以总会话为分母，p50/p95 以有时长样本为分母；flow 可能采样，
页面必须标采样与覆盖率。

会话行新增字段：`flow_id`、`close_reason`、`app_source`、`domain_source`、`sni`、`host`、`tls_version`、`vlan`。
查询参数新增：`flow_id`、`close_reason`、`app_source`、`domain_source`、`vlan`。

## DNS / 策略事件

`GET /api/v1/dns` 参数 `from to sender dev qname qtype rcode app_id limit cursor`，
返回 `{"rows":[...],"next_cursor":"","has_more":false}`。

`GET /api/v1/dns/health` 参数 `from to sender limit`：返回窗口内
`total/queries/responses/timeouts/paired/pairing_rate/legacy_rows`、
`unique_qnames/devices/upstreams/noerror/nxdomain/servfail/refused/other/trunc/any`、
`noerror_rate/answer_rate/empty_answer/slow_count/p50_ms/p95_ms`，
以及 `qtype_rows`、`rcode_rows`、`status_rows`、`upstream_rows`（含国家/省/市/区县/ISP）、
`failure_rows`（失败域名 Top）。查询数只统计 `direction=query`，应答/失败率只统计
`direction=response`；`direction=NULL` 只计入 `legacy_rows`，不混入新口径。
timeout 的 `elapsed_ms=3000` 是合成值，不进入 P50/P95；`other` 不含 timeout/NOTIMP 合并。

`GET /api/v1/dns/repeat` 参数 `from to sender limit`：以同 `dev+qname+qtype`
在 60 秒内再次 query 为“重复解析”；旧数据在无新 query 时按旧 response 兼容。
返回 `queries/repeat_queries/pairs/repeated_pairs/repeat_rate/window_seconds` 与 Top 明细。
DNS 日志没有 `cache_hit`，该指标只能表示“缓存未命中/重试候选”，不能称为缓存命中率。

`GET /api/v1/peers/structure` 参数 `from to sender limit`：
从 `flow_events` 按对端聚合，返回 `peers/total_bytes/total_flows/in_pct/top1_share/
top5_share/top10_share` 与 `rows`（peer/bytes_in/bytes_out/bytes_total/flows/devices/
share/in_pct/country/province/city/isp/geo_iso/geo_source）。`bytes_in` 是下行（s2c）、
`bytes_out` 是上行（c2s），`in_pct` 为下行占比；地理来自 `peer_geo` 最新态，ASN 数据源
不提供，不做。

`GET /api/v1/traffic` 参数 `from to sender dev dst flow_id type action phase mode policy_id limit cursor`。
行对象在旧字段（`type/desc/appname/appcname`）之外，透出 appdpi schema=2 的
`phase/hit_ts/flow_id/action/rule_desc/sched/app_name*/domain*/src_mac/src_host/district/
geo_iso/geo_source/pipe*/duration_ms/bytes_*/pkts_*/rtt_us/mss/retrans_*/ja3_known/
tcp_state/rulepack`；历史行缺失字段为 null 或省略。

## 设备 / 质量

`GET /api/v1/assets` → 设备资产（ip 快照最新态）：

参数：`sender`、`search`（IP/主机名/MAC 模糊）、`limit`（默认 500，最大 2000）。
返回 `dev, hostname, mac, bridge, vendor, vlan, ipver, inblacklist, online_ms, live,
conns, in_bytes, out_bytes, in_bps, out_bps, last_ts, last_flow_ts`；缺失字段为 `null`，
不补零。`last_flow_ts` 是最近 24h 内该设备最后一条 flow 的时间，仅用于在线判定辅助，
不参与累计流量/排名口径。

`GET /api/v1/devices` → `{"rows":[{"sender":"...","schema_version":2,"engine":"1.0.0",
"rulepack":"...","app_top_n":8,"geoip":"...","sampling":{...},
"capabilities_by_type":{...},"first_seen":"...","last_seen":"..."}]}`

`GET /api/v1/devices/concurrency` 参数 `from to sender limit`：
从 ip 快照计算设备并发基线，返回 `devices/active_devices/total_samples/p50/p95/peak`
与 `rows`（dev/mac/bridge/samples/active_samples/p50/p95/peak/peak_ratio/online_ms/
last_seen）。`conns=0` 是离线/空闲，不计入 p50/p95 分母；`p50/p95` 使用 `conns>0`
的活跃样本。

`GET /api/v1/quality?from&to` → `{"batches":0,"records":0,"accepted":0,
"duplicates":0,"rejected":0,"expired":0,"last_batch_at":null,
"devices":[{"sender":"...","last_seen":"...","lag_seconds":0,"rulepack":"...","sampling":{}}],
"recent_errors":[{"id":1,"received_at":"...","sender":"...","type":"flow","seq":1,"reason":"..."}]}`

质量响应新增 `field_coverage`：按 sender/type/field 返回 `rows/filled/fill_rate/declared`；`declared` 来自 capabilities。NULL 是旧数据/未采集，不是 0。

## ingest

`POST /v1/ingest`，`Content-Type: application/x-ndjson`，可选 `Content-Encoding: gzip`，
`Authorization: Bearer <APPLOG_INGEST_TOKEN>`。每行一个 JSON 记录。

```json
{"accepted": 8, "duplicates": 0, "rejected": 0, "expired": 0, "batch_id": 12}
```

- 只在事务提交后返回 `200`；数据库失败返回 `500`，appdpi 会保留 spool 重试。
- 同 `(sender, boot, t, seq)` 重复投递返回 200，`duplicates` 增加，不重复计数。
- 解析失败/超保留期的行进入 `ingest_errors` 或计为 `expired`，不阻塞整批。


### 导出（CSV）

| 端点 | 行数上限 | 说明 |
|---|---|---|
| `GET /api/v1/export/top` | 10000 | 参数同 `/api/v1/top`（含 `sort`/`order`），导出全部匹配行 |
| `GET /api/v1/export/sessions` | 100000 | 参数同 `/api/v1/sessions`，忽略 `cursor`，按 `ts desc` 导出 |
| `GET /api/v1/export/dns` | 100000 | 参数同 `/api/v1/dns`，忽略 `cursor`，按 `ts desc` 导出 |

- 响应：`text/csv; charset=utf-8`，带 UTF-8 BOM，`Content-Disposition: attachment`。
- 鉴权：`Authorization: Bearer <token>`，与查询接口一致。
- 限流：单实例同时只允许一个导出任务，重复请求返回 `429`。
- 导出时间范围沿用查询参数；自定义区间可更早，超过行数上限时截断，不报错。


### 后台导出任务

同步导出之外，可创建后台任务，文件保存在服务端，完成后下载：

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/v1/export/jobs` | `{"kind":"top|sessions|dns","params":{...}}`，参数同对应同步导出 |
| GET | `/api/v1/export/jobs` | 最近任务，`limit` 默认 50；admin 看全部，viewer 只看自己 |
| GET | `/api/v1/export/jobs/{id}/download` | 下载已完成文件；未完成 409，不存在 404/410；非本人且非 admin 返回 403 |

任务状态：`pending` → `running` → `done` / `failed`。文件目录由 `APPLOG_EXPORT_DIR` 指定
（默认 `data/exports`）；单实例仍只允许一个导出任务，重复任务会失败并记录原因。

## 分析接口（日志价值挖掘）

### GET /api/v1/experience

参数：`from` `to` `sender` `dim=app|ifname|domain` `limit`（默认 50）。
返回整体与分组：`flows/bytes/pkts`、`rtt_p50_us/rtt_p95_us/clnt_p95_us`、
`mss_avg`、`retrans_rate`、`rtt_flows/rtt_missing`。
RTT 只统计 `rtt_us>0` 的流，缺失单独计数；重传率 = 重传数 / 包数。

### GET /api/v1/dns
DNS 行在 v2 增加 `direction`、`dns_id`、`query_ts`、`elapsed_ms`、`status`、`answers_count`、`min_ttl`、`aaaa`、`cname`、`query_size`、`response_size`、`tc`。
查询参数增加 `direction=query|response`、`status`。query/response 是两条记录，列表不会自动合并。
/intel

参数：`from` `to` `sender` `limit`（默认 50）。
与上一等长窗口对比，返回 `qname,hits,prev_hits,delta,change,devices,nxdomain,ok,answers,linked`。
`linked` 是“同一设备、DNS 应答 IP、5 分钟内出现 flow”的启发式计数，不是精确归因。

### GET /api/v1/assets/behavior

参数：`from` `to` `sender` `limit`。
返回每设备 `flows/bytes/peers/domains/short_flows/new/fanout_alert`，以及
`conflict_ips`（同 IP 多 MAC）和 `conflict_macs`（同 MAC 多 IP）。
`first_seen` 来自 `device_assets`，用最早 ip 快照回填；fan-out 是启发式（>=20 且 > 中位数 3 倍）。

### GET /api/v1/traffic/intel

参数：`from` `to` `sender` `limit`。
返回策略命中汇总：`total/total_bytes/devices/policies/dryrun/enforce/allow/deny/shape/hit/end`；
`policy_rows` 增加 `action/rule_desc`，`device_rows` 增加 `bytes`；新增 `action_rows`（动作/类型）、
`app_rows`（应用/分类/字节）、`region_rows`（国/省/市/区县）、`phase_rows`（hit/end）。

### GET /api/v1/identification/coverage

按 flow 事件统计应用/域名识别覆盖率、`app_source`/`domain_source` 来源构成、未知流量 Top 和设备覆盖。参数 `from/to/sender/limit`。`legacy` 表示窗口内存在没有 source 字段的旧数据，不能当作 `none`。

### GET /api/v1/traffic/join

统计 v2 traffic 的 `flow_id` 与 flow 的匹配覆盖：`total/with_flow_id/matched/unmatched/coverage/rows`。flow 采样/最小字节过滤会造成天然缺口，不能把覆盖率当 100% 要求。

### GET /api/v1/anomalies

参数：`from` `to` `sender`。
汇总体验（重传/RTT）、设备（fan-out、IP↔MAC）与域名（NXDOMAIN）启发式异常，返回
`items[{kind,severity,entity,metric,value,detail}]`；不持久化告警状态。

## 保存视图与定时报表

### GET/POST `/api/v1/views`，DELETE `/api/v1/views/{id}`

保存视图按登录用户隔离：`{"name","path","params":{...}}`；`params` 会作为 query 打开页面。
只允许 `path` 以 `/` 开头。

### GET/POST `/api/v1/reports`，DELETE `/api/v1/reports/{id}`

GET 对 admin 返回全部、对 viewer 只返回自己创建的任务；POST/DELETE 仅 admin。
创建定时摘要：`{"name","interval_hours","webhook"}`。调度器每分钟检查到期任务，生成最近
24 小时 Markdown 摘要；配置 `webhook` 时 POST：

```json
{"name":"日报","generated_at":"...","markdown":"# applog 日报 ..."}
```

状态：`ok` / `error` / `webhook_error`；`last_report` 保留最近一次内容供页面查看。
webhook 仅允许 http(s)，超时 10 秒；不做重试/抑制，失败只记录状态。
