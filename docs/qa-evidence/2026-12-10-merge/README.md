# 板块去重后验收证据（2026-12-10）

- `metrics-1440.json`：21 条路由 × 亮/暗色，0 console/page/network error、0 文档横向溢出。
- `viewports.json`：21 条路由 × 1280/1920。
- `top-app-full-light.png`：`/top` 应用维度全量榜单（实测 136 个应用，7 页）。
- `merge-top-peer-light.png` / `merge-top-peer-dark.png`：`/top` 对端维度（归属、设备数、方向、集中度）。
- `merge-devices-light.png` / `merge-devices-dark.png`：`/devices` 合并资产状态/MAC/当前有效速率。

原 `/peer-structure`、`/assets` 已移除；判据分别并入 `/top` 对端维度与 `/devices`。
完整结论见 [`../../APPDI-V2-QA.md`](../../APPDI-V2-QA.md)。
