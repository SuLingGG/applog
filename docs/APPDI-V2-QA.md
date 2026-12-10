# appdpi v2 字段与看板验收（2026-12-10）

> 目标：确认 appdpi `schema=2` 新字段在 applog 落库、API 与前端可用，且历史 NULL 不被当作 0。
> 代码基线：`feat/doona-arco-refactor-20261209` 的 v2 实现（本文件与实现同批提交）。
> 证据目录：v2 功能验收 `docs/qa-evidence/2026-12-10-v2/`；板块去重后的 21 路由验收 `docs/qa-evidence/2026-12-10-merge/`。

## 1. 范围

本次新增/升级的页面与能力：

| 模块 | 路由 | 变更 |
|---|---|---|
| 识别覆盖 | `/identification` | 新页面：app/domain 来源、未知流量 Top、设备覆盖、现代/旧数据口径 |
| DNS 解析分析 | `/dns-analysis` | 查询/应答/超时/配对/NOERROR/空答案/P50/P95、状态与上游、旧数据提示 |
| DNS 查询 | `/dns` | query/response 列，direction/status 筛选，应答成功率按 response 统计 |
| 会话结构 | `/session-structure` | FIN/RST/idle 结束原因卡 |
| 会话查询 | `/sessions` | flow_id/close_reason/app_source/domain_source/VLAN 筛选，详情来源/SNI/TLS/结束原因 |
| 对端判据 | `/top` 对端维度 | 归属/运营商、设备数、窗口占比、下行占比、Top1/5/10 集中度（原 `/peer-structure` 并入） |
| 策略分析 | `/traffic-intel` | 策略命中→flow join 覆盖卡；无 v2 样本时明确显示无样本 |
| 数据质量 | `/quality` | 字段可观测性表：字段/声明/样本/有值/填充率 |
| 设备资产 | `/devices` | 资产状态/MAC/主机名/黑名单/VLAN/当前有效速率（原 `/assets` 并入） |
| 异常中心 | `/anomalies` | DNS 质量、TCP RST、QoE 缺失、识别覆盖、速率有效性、策略 join 等判定 |
| Top 排名 | `/top` | 全量 flow 聚合；应用/域名/对端/设备/端口/接口不再受快照 top-N 截断；实测近 24h 应用 136 个、7 页；相对时间每次查询重新取当前时间 |

合并重复板块后全站 **21 条路由**（移除 `/peer-structure`、`/assets`）；去重后验收证据见 `docs/qa-evidence/2026-12-10-merge/`。

## 2. 自动化与接口验证

### 2.1 Go

```sh
cd /home/suling/Workspace/applog
go test ./...
APPLOG_TEST_DSN='postgres://applog@127.0.0.1:55432/applog_test?sslmode=disable' go test ./... -count=1
go vet ./...
gofmt -l .
git diff --check
```

结果：全部通过。`internal/store/v2_fields_integration_test.go` 覆盖：

- DNS v2 列（direction/status/elapsed/answers/min_ttl/aaaa/cname/tc）与 health 新口径；
- flow v2 列（flow_id/app_source/domain_source/sni/host/tls_version/vlan/close_reason）；
- IP/device asset 速率有效性和 `peer_geo` 落库；
- `/identification/coverage`、`/traffic/join`、session close、field coverage；
- 历史行 NULL 不进入新分母。

### 2.2 前端

```sh
cd web
pnpm typecheck
pnpm build
```

结果：`vue-tsc --noEmit --skipLibCheck` 通过；生产构建通过（约 4.5 MB）。

### 2.3 开发库接口 smoke

```sh
TOKEN=$(curl -s -X POST http://127.0.0.1:18080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin"}' | jq -r .token)

curl -s -H "Authorization: Bearer $TOKEN" \
  'http://127.0.0.1:18080/api/v1/dns/health?from=2026-12-09T00:00:00Z&to=2026-12-10T00:00:00Z'
curl -s -H "Authorization: Bearer $TOKEN" \
  'http://127.0.0.1:18080/api/v1/identification/coverage?from=2026-12-09T00:00:00Z&to=2026-12-10T00:00:00Z'
curl -s -H "Authorization: Bearer $TOKEN" \
  'http://127.0.0.1:18080/api/v1/anomalies?from=2026-12-09T00:00:00Z&to=2026-12-10T00:00:00Z'
```

结果：`/dns/health`、`/identification/coverage`、`/anomalies`、`/quality` 均 200；异常中心实际返回 `fanout/retrans/rtt/qoe_missing/tcp_rst/dns_client_fanout/dns_legacy_mixed/identification_coverage/rate_validity/ip_conflict` 等类型。

## 3. 全路由 UI 验收

### 3.1 1440 亮/暗色

- 21/21 路由加载成功；**0 console error、0 page error、0 请求失败**。
- 文档横向溢出：0；页面根 padding 统一 16px。
- 新页面表格/卡片有数据：
  - `/identification`：4 张卡、4 张表（来源、未知 Top、设备覆盖）。
  - `/dns-analysis`：6 张卡、6 张表。
  - `/quality`：字段可观测性表有 31 行（含 TCP/UDP、flow、DNS、peer、IP、traffic）。
  - `/session-structure`：结束原因卡可见 FIN/RST/idle。
- 暗色卡片背景一致，无白块。

证据：`metrics-1440.json` 与目录内 `*-light.png` / `*-dark.png`。

### 3.2 1280 / 1920

- 21 个路由 × 2 宽度：0 console/page error，0 文档横向溢出。
- 宽表在卡片内部横向滚动，不推动页面。
- 证据：`viewports.json`。

### 3.3 宽表 200 行

在 1440、1920 对 `/top`、`/sessions`、`/devices` 选择“200 条/页”：

- 表体可横向滚动；表头同步滚动（`scrollLeft === headerScrollLeft`）。
- 右侧操作列可见，无行错位。
- `/sessions` 实际渲染 200 行。

### 3.4 侧栏与搜索

- 侧栏 210px ↔ 64px 折叠正常，内容区随之调整。
- 搜索框占位“搜索页面 / 菜单（支持拼音）”；菜单可打开。
- Top 维度包含 VLAN；未知 VLAN 显示“未知”。

### 3.5 异常中心时序

异常中心聚合多个 store 查询，开发库 24h 全量约 1.3–1.5s；页面在加载完成后显示 52 项（含 Fan-out/重传/QoE/识别覆盖/速率有效性等）。截图 `anomalies-final.png` 在 3.5s 等待后采集，避免把加载中误判为空表。

## 4. 当前开发库口径（仅证据，不是生产基线）

- DNS：约 9.7 万条历史 `direction=NULL` 行；新 query 约 2.8k、response 约 3.3k。页面明确提示“存在旧 DNS 数据”，不把历史行混入 query/response 比率。
- flow：旧行 25.6 万条无 source；有 source 的现代行约 1.15 万条。`/identification` 用 `modern_flows` 作分母，应用识别率约 45.6%、域名识别率约 37.6%（当次样本）。
- `peer_geo` 已有行，对端页显示国家/运营商；缺失地理显示“—”。
- 速率有效性：1s/60s 有效样本比例低，`/quality` 直接显示填充率；`/devices` 仅在 validity=1 时优先使用，不把缺失当 0。
- traffic v2：当前开发库 `traffic_events` 最大时间早于默认 24h 窗口，且没有 v2 flow_id 样本；`/traffic-intel` 的 join 卡显示“暂无 v2 策略事件或 flow_id”，这是 gate 行为，不是 0% 覆盖率假结论。若切到包含 12-08 的时间范围可看到旧策略事件。

## 5. 已知限制

- 所有阈值为初始观察值（info/warn），未做生产告警校准。
- `flow_id` 只在设备本次启动内稳定；join 使用 sender + 时间邻域，未做跨重启持久化。
- DNS `dns_id` 16 位，配对按 `(dns_id, dev, peer, qname, qtype)`，允许碰撞/未配对。
- traffic 与 flow 均可能采样，join 覆盖率不能当完整率；`flow_min_bytes` 非随机过滤。
- 异常中心没有对“字段 capability 声明但填充 0”的逐字段告警，放在 `/quality` 字段可观测性表中展示。
- 开发库不是完整 v2 生产样本，DNS/识别率数字不能直接作为生产验收值。
