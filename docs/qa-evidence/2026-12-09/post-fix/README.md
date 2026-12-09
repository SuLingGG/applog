# 2026-12-09 修复后复检证据

- 基线 commit：修复工作提交（见仓库最新 `fix(web)` / `docs:` 提交）
- 环境：Chromium headless，1440×1000；另测 1280/1920
- 主题：亮色、暗色
- 截图前禁用 transition/animation

关键文件：

- `session-structure-light.png` / `session-structure-dark.png`：磁贴统一 plain 后
- `top-200-left.png` / `top-200-scrolled.png`：200 条/页、横向滚动前后、表头同步
- `sessions-200.png`：移除低填充域名列后
- `assets-light.png` / `domain-intel-light.png`：页面 padding 与低填充列处理
- `search-open.png`：搜索承诺收窄后的展开态
- `sidebar-expanded.png` / `sidebar-collapsed.png`：唯一图标后的侧边栏展开/64px 折叠
- `metrics-1440.json`、`metrics-viewports.json`、`dark-viewports.json`、`tables-200.json`：测量原始数据

详细结论见 `../../FRONTEND-QA-REPORT.md` 的“修复后复检”章节。
