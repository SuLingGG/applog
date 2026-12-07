# 更新日志

## 2026-12-08

### 新增

- 新增 appdpi NDJSON 日志接入：支持 gzip、Bearer token、逐行解析、按 `(sender, boot, t, seq)` 幂等，事务提交成功后才返回 2xx。
- 新增 PostgreSQL 存储：设备/应用/域名/接口维度表，会话、DNS、策略事件与分钟快照按 UTC 天分区。
- 新增预聚合：按分钟/小时/天写入 `dev/app/domain/peer/port` 维度，查询按时间范围自动选择粒度。
- 新增总览、Top 排名、会话查询、DNS、策略事件、设备与接入质量 API。
- 新增前端总览、Top 排名、会话查询页面，表格服务端分页。
- 新增 Docker Compose 部署：applog + PostgreSQL 16 + nginx（TLS 终止），附自签名证书生成。
- 新增真实 appdpi NDJSON 回放脚本与样例。

### 优化

- 速率、峰值与均值由相邻 60 秒快照的累计 counters 计算，不依赖引擎侧峰值状态。
- 会话与 DNS 查询使用 keyset 分页，避免深翻 OFFSET。
- 原始事件与快照分区按天整体删除，不做大表 DELETE。

### 修复

- 兼容 appdpi `c0596ca` 的 Authorization 头缺少 CRLF 的缺陷，避免启用 token 时 ingest 永久 401、spool 无法排空。
- 应用/域名维度没有分方向字节时显示为“—”，不再用 0 B 冒充。
- 会话 TCP 状态按 appdpi 契约映射（中流/SYN/握手完成/有数据/FIN-RST）。

### 其他

- 增加解析、ingest 协议、鉴权、聚合与查询测试；集成测试覆盖幂等与速率计算。
- 真机 live 抓包与 appdpi spool 断网恢复验证通过；合成数据下 30 天 Top P95 5.6 ms、7 天会话 P95 4.9 ms。
