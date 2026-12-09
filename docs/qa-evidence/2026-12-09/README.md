# 2026-12-09 前端 QA 证据

- 基线 commit：`8b7347a`
- 执行时间：2026-12-09 13:00 左右
- 环境：Chromium headless，1440×1000；1280/1920 为测量视口
- 主题：亮色、暗色；截图前禁用 CSS transition/animation

文件说明：

- `*-light.png` / `*-dark.png`：1440 视口关键页面截图
- `top-200-light.png`、`sessions-200-light.png`：200 条/页表格状态
- `sidebar-collapsed-*.png`：侧边栏折叠状态
- `search-results-*.png`：全局搜索展开态
- `metrics-1440.json`：22 路由亮/暗色 DOM 测量原始数据
- `metrics-viewports.json`：1280/1920 路由测量
- `tables-200-correct.json`：200 条/页表格列与空列统计
- `dark-viewports.json`：1280/1920 暗色卡片背景检查

详细 finding 见 `../../FRONTEND-QA-REPORT.md`。
