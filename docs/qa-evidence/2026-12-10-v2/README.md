# appdpi v2 前端验收证据（2026-12-10，合并前基线）

> 本目录记录板块去重前的 23 路由基线；移除 `/peer-structure`、`/assets` 后的 21 路由验收见 [`../2026-12-10-merge/`](../2026-12-10-merge/)。

- `metrics-1440.json`：23 条路由 × 亮/暗色，记录 console/page/network error、文档宽度、卡片/表格/insight 几何。
- `viewports.json`：23 条路由 × 1280/1920 的文档宽度与错误。
- `*-light.png` / `*-dark.png`：v2 相关重点页面截图。
- `anomalies-final.png`：异常中心等待 3.5s 后的完整表格，避免把加载中误判为空。

采集条件：本机 `applog` `:18080`，Chromium headless 1440×1000（viewports 为 1000 高），登录 `admin`，时间范围默认近 24h。
完整结论见 [`../../APPDI-V2-QA.md`](../../APPDI-V2-QA.md)。
