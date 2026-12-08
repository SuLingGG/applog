# applog v0.2.0

首个 MVP 收尾版本：appdpi 流量日志 → PostgreSQL → 查询 UI 的完整可运行链路。

## 内容

- **接入**：gzip NDJSON、Bearer、逐行解析、`(sender,boot,t,seq)` 幂等、事务提交后 2xx、spool 失败重试。
- **存储**：UTC 天分区；`agg_1m/1h/1d` 预聚合；按区间自动选粒度；保留期 DROP 分区。
- **查询**：总览、Top、会话、DNS、策略、设备、数据质量；服务端分页；Top/设备服务端排序；
  Top/会话/DNS CSV 导出（单并发、行数上限）；时间预设最多 30 天，自定义可选更早。
- **权限**：admin/viewer 两角色；bcrypt；改密；viewer 只读。
- **可观测**：`/metrics` 存活、库大小、ingest 批次/错误、最近接收、分区数。
- **部署**：Docker Compose（applog + PG16 + nginx TLS 终止）；自签证书脚本。
- **性能**：30 天 102 万 flow 合成数据，Top 30d p95 2ms、会话 7d p95 1ms、总览 30d p95 9ms。
- **真实链路**：appdpi `c0596ca` pcap → nginx 明文反代 → applog；断网 spool 补发；采样声明落库。

## 升级注意

- 首次启动新增 `users` 表并创建管理员；已有库升级同样执行迁移。
- 默认管理员密码来自 `APPLOG_ADMIN_PASSWORD`，**只在首次创建时生效**；之后请用改密接口。
- viewer 账号不能调用用户写接口；查询/导出不受影响。
- `/metrics` 不鉴权，暴露公网前请在反代加白名单。
- appdpi 不支持 `https://`；本版本按 B 方案使用可信内网 nginx 明文反代。

## 验证

- `gofmt` / `go vet` / `go test ./...`
- PG18 集成测试（含 RBAC、保留期、30 天聚合、Top 排序）
- `pnpm typecheck` / `pnpm build`
- 真实 appdpi pcap + nginx + spool 断网恢复
- `docs/PERF.md` 压测基线

## 已知边界

- Compose 镜像构建在本次发布环境因外网 `go mod download` 失败未完成；`docker compose config` 通过。
- PG 测试在本机 18.7，Compose 默认 16 未在本次重跑。
- 未在 OpenWrt 上做在线 `--iface` 抓包；TLS 段按 B 方案不加密。
- 浏览器验证为 Chromium 1440×900，深色/移动端未验。
