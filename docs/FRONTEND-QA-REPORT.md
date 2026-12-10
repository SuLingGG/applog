# applog 前端 QA 报告

> 2026-12-10 追加：本报告是 v2 功能前的首轮基线（22 条路由）。后续新增 `/identification`，并在板块去重时移除 `/peer-structure`、`/assets`；当前全路由为 21 条。v2 字段/合并说明见 [`APPDI-V2-OPPORTUNITIES.md`](APPDI-V2-OPPORTUNITIES.md) 与 [`APPDI-V2-QA.md`](APPDI-V2-QA.md)。

- **修复前基线 commit**：`8b7347a`
- **执行日期**：2026-12-09（首轮 QA + 修复后复检）
- **数据时间窗**：约 2026-12-08 13:00 — 2026-12-09 13:00（页面默认 24 小时）
- **执行方式**：Chromium headless，登录 `admin`，截图前禁用 CSS transition/animation
- **范围**：`web/src/router/modules/home.ts` 全部 22 条路由，含 `/devices/:dev`
- **本轮边界**：首轮只做 QA；修复轮已按 findings 修改代码并重新执行全路由复检（见 §0）

## 0. 修复后复检（2026-12-09）

本轮按 findings 修复后重新执行全路由 QA：

- 22 条路由、亮/暗色：0 console error、0 请求失败、0 文档横向溢出。
- 1280/1440/1920 亮/暗色：卡片仍是 `rgb(35,35,36)`，正文底色 `rgb(23,23,26)`。
- 全部分析页 `PageInsight` 已统一为 **plain KPI**，不再渲染空灰轨道/部分比例线。
- 7 个贴边页面和详情页已统一 16px page padding；`/top` 查询区到磁贴恢复 12px。
- 宽表改为原生内层横向滚动：以上三档宽度实测 wheel/Shift+wheel 后 `scrollLeft` 变化，表头 inner wrapper 同步，200 条/页可用。
- `/devices` 已支持 200 条/页；侧边栏 210↔64px 实测正常、可见图标已去重；搜索承诺收窄为“页面 / 菜单”。
- 上下行标签、表头背景、低填充列、技术 placeholder、搜索 footer 颜色已处理。

| ID | 状态 | 说明 |
| --- | --- | --- |
| P1-01 | 已修复 | 原生横向滚动可用；表头同步；滚动条可发现性仍需真实浏览器确认 |
| P1-02 | 已修复 | 7 页 + 设备详情统一 16px padding |
| P1-03 | 已修复 | 分析页 `PageInsight` 全部 plain；Dashboard 保留 5 张 sparkline 作为受控总览变体 |
| P1-04 | 部分修复 | 文案已收窄为页面/菜单；“设备/IP/域名搜索”仍未实现，设计文档仍待裁决 |
| P1-05 | 已修复 | `/dashboard`、`/top`、`/devices`、`/assets`、详情页标签按 `bytes_in=下行`、`bytes_out=上行` 修正；`internal/store/ingest.go:602` 注释确认 `bytes_in=下行=s2c` |
| P2-01 | 已修复 | `/top` 方向列按数据存在性隐藏；`/sessions` 移除域名主列；`/assets`、`/behavior` 低填充列隐藏 |
| P2-02 | 已修复 | `/devices` 增加 200 条/页 |
| P2-03 | 部分修复 | session/dns-analysis header 统一 14/16；Dashboard 自定义 KPI padding 作为独立变体保留 |
| P2-04 | 已修复 | 移除 `.filter-bar` 的 14px margin，恢复 12px gap |
| P2-05 | 已修复 | 路由可见图标已无重复 |
| P2-06 | 已修复 | sessions/dns/traffic 的原始字段 placeholder 改为中文提示；`全部 sender` 改为“全部采集端” |
| P2-07 | 待处理 | 设计文档仍是 16 页/16px/5 KPI/搜索设备域名的旧口径，需产品确认后同步 |
| P3-01 | 待确认 | 行高仍是内容 40px + 1px 线 = 41px，需明确文档 40px 是否含线 |
| P3-02 | 已修复 | 亮色表头使用 `--rp-overlay`；暗色用 `--rp-base`，避免半透明白叠加发灰 |
| P3-03 | 已修复 | 搜索 footer 改用 token |
| P3-04 | 部分处理 | 已删除未引用 `ReCol`、`ReSegmented`，合并 `.table-card` 重复定义；Dashboard KPI 与 PageInsight 仍是两套实现 |

**仍未解决/需决策**

- 真实设备/IP/域名搜索未做；当前只是把承诺改准确。
- 设计文档与实现的页面数、间距 16/12、5/4 磁贴、搜索范围仍未裁决。
- 行高 41 与文档 40、Dashboard KPI 与 PageInsight 两套变体保留为规格问题。
- 暗色表头从 overlay 改为 base 属于对设计文档的偏离，需设计确认。

## 1. 首轮结论（修复前）

没有发现 P0。发现 **5 个 P1**、**7 个 P2** 和 **4 个 P3/待确认项**。当前前端的主要风险不是单个页面偶发错位，而是三类体系性问题：

1. 宽表在 1440 宽度下需要横向滚动，但滚动条 thumb 实际占满容器，鼠标滚轮、Shift+滚轮、拖动都无法移动，导致右侧列不可达。
2. 7 个页面根容器缺少左右 16px padding，表格/卡片直接贴住 sidebar 和窗口右侧；其余页面是 226→1424，这 7 页是 210→1440。
3. `PageInsight` 磁贴的 visual 变体没有统一：同一行同时存在彩色比例线、空灰轨道和无填充轨道；Dashboard 又是另一套 5 张 sparkline KPI。

## 2. 覆盖与基础结果

| 检查项 | 结果 |
| --- | --- |
| 全路由亮/暗色 | 22/22 路由加载成功；1440 亮/暗截图齐全 |
| 控制台/页面异常 | 0 |
| 请求 4xx/5xx、requestfailed | 0 |
| 1280 / 1440 / 1920 文档横向溢出 | 0 |
| 暗色文字/卡片 | 22 页卡片均为 `rgb(35,35,36)`，页面底色 `rgb(23,23,26)`；1280/1920 抽查同样通过 |
| 侧边栏 | 210px ↔ 64px；图标 16×16 居中，无裁切；激活态存在 3×14px 指示条 |
| 表格基础规格 | 表头 38px；可视行高 41px（40px 内容 + 1px 分割线）；单元格左右 padding 12px；横向线 1px |
| 200 条/页 | 首轮：`/top` 可选 200（当前数据 51 条）；`/sessions` 可选 200（有 200 条）；`/devices` 最大 100。修复后 `/devices` 已支持 200（见 §0） |
| 搜索 | 菜单标题搜索可用；IP/域名搜索结果为空 |
| 控制台截图时间 | 2026-12-09 13:00 左右 |

> 说明：浏览器文档没有横向溢出，不代表表格内部没有横向溢出。本轮单独测量了表格 body table 宽度。

## 3. Findings

### P1-01 宽表横向滚动不可用，右侧列不可达（已修复）

**页面**：`/top`、`/sessions`、`/devices`；`/dns`、`/assets` 在 1280/1920 下也存在宽表。

**现象**：

- 1440 下 `/top` 表格内容宽 1920px，可视区 1146px；`/sessions` 1530/1146；`/devices` 1340/1146。
- 表头只显示前 10 列左右，`连接数/峰值上行/峰值下行/平均上行/平均下行/采样数` 等列在右侧，但页面没有可见、可用的横向滚动。
- `.vxe-table--scroll-x-handle` 宽度也是 1146px，与容器同宽；设置 `scrollLeft`、鼠标横向 wheel、Shift+wheel、拖动 handle 后，表格 transform 始终为 `translate(0px, 0px)`。
- 1920 下 `/top` 仍为 1920/1626；`/dns` 1710/1626；`/assets` 1790/1658。
- 截图：`qa-evidence/2026-12-09/top-200-light.png`、`sessions-200-light.png`。

**影响**：用户无法查看或操作被截断的列；`/top` 的速率/采样列、`/sessions` 的用时/TCP 状态/Sender、`/devices` 的部分速率列实际不可达。

**建议**：

- 检查 VXE `scroll-x` 配置和本项目对 `.vxe-table--scroll-x-*` 的样式覆盖，确保 thumb 宽度按内容比例计算。
- 如果不能稳定修复，至少提供列显隐/列选择器，并把非主列默认隐藏；不要让列“存在但不可达”。
- 修复后必须在 1280/1440/1920 三档、200 条/页下验证 scrollLeft、拖动、wheel 和固定右列。

### P1-02 7 个页面内容贴边，页面左右 padding 不一致（已修复）

**页面**：`/domain-intel`、`/experience`、`/behavior`、`/assets`、`/export-jobs`、`/saved-views`、`/reports`。

**证据**：

- 标准页面：`.main-content` padding 16px，卡片范围约 `x=226 → 1424`。
- 上述 7 页：`.main-content` padding `0 0 16px`，表格卡片 `x=210 → 1440`，直接贴住 sidebar 和窗口右侧。
- 截图：`qa-evidence/2026-12-09/domain-intel-light.png`、`assets-light.png`。

**影响**：跨页切换时内容宽度和视觉重心跳变；表格最右列贴边，和标准页面的 16px 呼吸感不一致。

**建议**：页面根容器统一使用同一 page padding token；如果表格卡片需要全宽，应通过明确的“full-bleed”变体实现，不要默认 padding 为 0。

### P1-03 磁贴 visual 混用，Dashboard 与 PageInsight 两套体系（已修复·分析页）

**页面**：`/top`、`/sessions`、`/session-structure`、`/peer-structure`、`/dns-analysis`、`/traffic-intel`、`/traffic`、`/devices`、`/device-concurrency`；`/dashboard` 另用一套 5 张 sparkline KPI。

**现象**：

- `PageInsight` 每张卡片都渲染 4px `.insight-visual` 轨道，但只有传入 `progress` / `segments` 的卡片才有彩色填充。
- 同一行典型组合：
  - `/device-concurrency`：空轨道 / 绿色填充 / 空轨道 / 空轨道
  - `/peer-structure`：空轨道 / 空轨道 / 紫色填充 / 绿色填充
  - `/session-structure`：空轨道 / 紫色填充 / 黄色填充 / 空轨道
  - `/top`：空轨道 / 填充 / 填充 / 空轨道
- `/dns` 是少数四项全填充的页面；`/anomalies` 四项全为空轨道。
- Dashboard 是 5 张 122px 高的 sparkline KPI；分析页是 4 张 91/92px 高的 `PageInsight`，标签、数值、辅助文字层级也不同。
- 截图：`qa-evidence/2026-12-09/session-structure-light.png`、`peer-structure-light.png`、`dashboard-light.png`。

**影响**：用户会把空灰轨道误读为“比例接近 0”，并误以为所有磁贴都应带比例线；跨页看起来像不同产品。

**建议**：

- 组件显式化 `visual?: "none" | "progress" | "segments" | "sparkline"`，页面同一行只允许一种 variant。
- 无真实 0–100 分母的绝对数值使用 `plain`；比例信息放 hint，或将比例型指标单独排一行。
- 如果 `plain` 卡片不需要 visual，就不要渲染空轨道；需要保持高度时用透明占位，不显示灰底。
- Dashboard 和 PageInsight 选一套统一规格，或明确“总览 KPI”和“分析磁贴”两种受控变体，不要无规则并存。

### P1-04 全局搜索承诺设备/IP/域名，实际只搜菜单标题（部分修复）

**页面**：顶栏所有页面。

**证据**：

- 顶栏 placeholder：`搜索页面、设备、域名…`
- 展开后输入框 placeholder：`搜索菜单（支持拼音搜索）`
- 实际 `SearchModal` 只对 `menu.meta.title` 做过滤，没有 API 搜索。
- 输入 `结构`：命中“会话结构”“对端流量结构”，共 2 项。
- 输入 `设备并发`：命中“设备并发基线”，共 1 项。
- 输入 `192.168`：`暂无搜索结果`。
- 输入 `example.com`：`暂无搜索结果`。
- 截图：`qa-evidence/2026-12-09/search-results-light.png`、`search-results-dark.png`。

**影响**：用户会按 placeholder 搜索 IP/域名/设备，得到错误空结果；设计文档也把该能力列为搜索要求。

**建议**：实现 API-backed 搜索（页面 + 设备 + 域名/IP），补 loading、空结果、错误态、结果类型标签；若短期不做，必须把 placeholder 和设计文档改成“搜索页面/菜单”，不能继续承诺未实现能力。

### P1-05 上行/下行方向文案与后端语义可能相反（已修复·已确认）

**页面**：`/dashboard`、`/top`、`/devices`。

**证据**：

- `internal/store/ingest.go` 的注释为 `bytes_in = 下行 = s2c`，`bytes_out = 上行 = c2s`。
- 当前 `/top` 的指标/列把 `bytes_in` 标为“上行”，把 `bytes_out` 标为“下行”；`/devices` 同样；`/dashboard` 的 `bytes_in` 也标为“上行流量”。
- 新 `/peer-structure` 已按 `bytes_in=下行、bytes_out=上行` 实现。

**影响**：如果后端注释是权威语义，所有旧页面都会把下载/上传方向读反，属于数据解释错误，不只是文案问题。

**建议**：先与后端确认字段语义；确认后统一修正文案，不交换数据字段。若后端另有约定，补进文档并同步新看板。

### P2-01 200 条视图存在无数据列（已修复）

**页面与数据**：

- `/top`（应用维度，51 条）：`上行`、`下行` 均为 51/51 空；应随维度隐藏，或改成“该维度无方向数据”的提示。
- `/sessions`（200 条）：`域名` 162/200 为空（约 81%），仍作为主列；应默认隐藏或移入详情。
- `/assets`（48 条）：`主机名` 47/48、`厂商` 48/48、`VLAN` 48/48、`黑名单` 48/48 为空。
- `/behavior`（67 条）：`主机名` 66/67 为空。

**建议**：20% 以下填充率列默认隐藏；20%–50% 字段只作为特征列或详情字段。不要用 `—`/0 占位来维持列宽。

### P2-02 分页规格不一致，/devices 无法按 200 条验收（已修复）

- `/top`：`[20, 50, 100, 200]`，默认 20。
- `/sessions`：`[50, 100, 200]`，默认 50。
- `/devices`：`[20, 50, 100]`，默认 20；即使数据足够也无法选择 200。
- 三套分页器还分别使用数字页码和 cursor “还有更多”文案。

**建议**：统一主表分页规格和默认值；cursor 模式可保留文案差异，但每页条数选项应一致。`/devices` 至少提供 200，或在 QA 基线中明确它不属于 200 条验收表。

### P2-03 卡片 header/body padding 不统一（部分修复）

- 全局：header `14px 16px`，body `16px 18px`。
- `/session-structure`、`/dns-analysis`：header `10px 14px`，body `0px`。
- `/peer-structure`、`/device-concurrency`：header `14px 16px`，body `0`。
- 表格卡 body 为 0 是合理例外，但 header padding 不应页页不同。
- Dashboard 还存在 `11px 14px` / `8px 12px 12px` 的自定义卡片。

**建议**：抽出 `--rp-card-header-pad` / `--rp-card-body-pad`；表格卡 body 0 作为文档化例外，header 统一。

### P2-04 /top 查询区到磁贴的间距为 26px，其余页面为 12px（已修复）

- `.filter-bar` 自带 `margin-bottom: 14px`，父容器又设置 `gap: 12px`，实际间距 26px。
- 其他页面 query → insight → table 均为 12px。
- 截图可见 `/top` 查询区下方比 `/sessions` 多出一段空白。

**建议**：去掉 `.filter-bar` 的 margin，统一交给父容器 gap；或者把 filter-bar 纳入间距 token，避免 margin+gap 叠加。

### P2-05 侧边栏图标重复（已修复）

- `ep/data-line`：`/session-structure`、`/traffic-intel`、`/quality`
- `ep/cpu`：`/behavior`、`/device-concurrency`、`/assets`
- `ep/warning`：`/traffic`、`/anomalies`
- `/devices/:dev` 是隐藏详情路由，不计入导航。

**建议**：每个一级导航使用语义唯一图标；不能用一个重复图标替换另一个重复图标。折叠状态下已确认图标 16×16、无裁切、有 tooltip，问题仅在语义重复。

### P2-06 查询区技术字段直接暴露，提示文字风格不统一（已修复）

- `/sessions` placeholder 包含 `dev`、`peer`、`domain`、`ifname`、`app_id`、`proto`、`sport`、`dport`、`min_bytes`。
- `/dns`、`/traffic` 也有 `dev`、`dst`、`flow_id`、`policy_id` 等原始字段。
- 同时存在 `全部 sender` 这类中英混用。

**建议**：面向用户写中文标签，字段名放 tooltip 或帮助文字；如果必须保留原始字段，统一使用 code 样式，不要和中文标签随机混排。

### P2-07 设计文档与实现存在规格漂移（待处理）

详见第 5 节。最需要先裁决的是间距 16/12、磁贴 5/4 与 sparkline、页面 16/22、搜索范围。

### P3-01 行高 41px 与设计文档 40px 不一致（待确认）

- 表头 38px、单元格内容高 40px、底部 1px 分割线，`getBoundingClientRect()` 得到 41px。
- 所有表格表现一致；如果设计文档的 40px 指“含分割线总高”，则实现需调整 1px；如果指内容高，则文档需明确。

### P3-02 表头背景与设计文档不一致（已修复）

- 设计文档写明细表表头使用 `--rp-overlay` 浅底色。
- 当前 `.vxe-header--column` 背景是 `--rp-base`（亮色白、暗色 `#17171a`），表头与表体主要靠分割线区分。

**建议**：确认是有意改为 Ant Design 式纯白表头，还是遗漏；若保留当前样式，更新设计文档。

### P3-03 搜索 footer 使用硬编码颜色（已修复）

- `SearchFooter` 使用 `text-[#333] dark:text-white`，不是主题 token。
- 当前暗色显示正常，但违反“所有自定义组件绑定 token”的规范，后续主题调整会产生漂移。

### P3-04 重复实现与可清理代码（部分处理）

- `applog.scss` 中 `.table-card` 有两处定义（通用边框/overflow 与 flex 撑满），功能上可合并。
- Dashboard 自定义 `.kpi-card` 与 `PageInsight` 重复实现磁贴体系；不是死代码，但属于设计债。
- `web/src/components/ReCol/index.ts`、`web/src/components/ReSegmented/**` 当前未发现业务引用；`dark.scss` 仍保留 ReSegmented 样式。
- 全 22 个 view 均有路由入口；未发现 `TODO/FIXME/legacy` 标记，也未发现孤儿页面。

本轮未删除任何代码；删除前需按 `FRONTEND-QA.md` 的门禁逐簇执行。

## 4. 通过项

- 22 条路由亮/暗色加载成功，无 console error、无请求失败。
- 1440/1280/1920 均无浏览器文档级横向溢出。
- 暗色 22 页卡片统一为 `rgb(35,35,36)`；无白块。
- 侧边栏 210/64px 切换正常；图标 16×16、无裁切；激活态有 3px 指示条。
- 表格基础规格统一：header 38、cell padding 12、1px 横向分割线、数字列右对齐。
- 搜索菜单标题命中正常，新增路由可被搜到。
- 200 条/页在 `/top`、`/sessions` 可选择并加载；`/sessions` 实际 200 行。

## 5. 设计文档对照

| 文档要求 | 实现 | 判定 | 建议 |
| --- | --- | --- | --- |
| 栅格间距 16px | 多数页面 gap 12px | SPEC-CONFLICT | 先裁决；若以文档为准，统一改 token，不逐页修 |
| 卡片内边距 16–20px | 全局 16/18；部分 header 10/14；表格卡 body 0 | 部分不符 | 统一 header；表格卡 0 文档化 |
| 16 个页面 | 实际 22 条路由 | 文档滞后 | 更新页面清单，加入新看板与 DNS 解析分析 |
| 侧边栏分组 | 4 组 + 管理页；文档未含新看板 | 文档滞后 | 更新分组说明与路径 |
| KPI Sparkline 5 列 | Dashboard 5 张有 sparkline；分析页 4 张无 | 体系冲突 | 统一组件或明确两种变体 |
| 搜索页面/IP/域名/设备 | 只搜菜单标题 | 功能缺口 | 实现 API 搜索或修正承诺 |
| `/domainIntel` | 实际 `/domain-intel` | 文档路径错误 | 统一路径 |
| 表头 38px、行高 40px | 38 / 41（含 1px 线） | 基本符合，1px 待确认 | 明确 40 是否含边框 |
| 表头浅底色 `--rp-overlay` | 实际 `--rp-base` | 待确认 | 更新文档或改样式 |
| 210/64px、3px 指示条 | 210/64、3px×14px | 通过 | 保持 |
| `html.dark` 或 `data-scheme` | `html.dark` | 通过 | 保持 |

## 6. 修复顺序

1. **P1-01 表格横向滚动**：影响数据可达性，最先修。
2. **P1-02 页面 padding**：7 页统一 page padding。
3. **P1-03 磁贴变体**：先定组件 API，再改页面。
4. **P1-04 搜索**：先决定“缩范围”还是“补 API”。
5. **P1-05 方向文案**：后端确认后统一修。
6. **P2-01/02**：空列与分页规格。
7. **P2-03/04**：卡片 padding 与 filter gap。
8. **P2-05/06**：图标唯一化与提示文案。
9. **P2-07/P3**：文档同步、行高/表头色、硬编码颜色。
10. **清理项**：按门禁逐簇删除，不混在视觉修复提交中。

## 7. 未验证项与反证条件

- 本轮是 headless Chromium，不代表 Safari/Firefox 的滚动条与字体表现；需补一轮真实浏览器手工验收。
- 实时数据在变化；本报告的 200 行空列比例基于 2026-12-09 13:00 左右的数据窗口，不能当作长期统计结论。
- 如果 VXE 横向滚动另有隐藏的列选择器/键盘操作，P1-01 可降级；当前可见 UI 未暴露该入口，用户无法发现。
- 如果后端确认 `bytes_in` 的用户语义就是“上行”，P1-05 不是缺陷，但必须同步 `ingest.go` 注释、`peer-structure` 文案和设计文档，避免两套解释。
- 设计文档若被判定为非权威草案，间距/5 磁贴/页面清单相关问题应转为 `SPEC-CONFLICT`，不按页面 bug 处理。

## 8. 证据索引

### 修复前

- `qa-evidence/2026-12-09/dashboard-light.png`：Dashboard 5 张 sparkline KPI
- `qa-evidence/2026-12-09/session-structure-light.png`：PageInsight 混合 visual
- `qa-evidence/2026-12-09/peer-structure-light.png`：PageInsight 混合 visual + 方向列
- `qa-evidence/2026-12-09/domain-intel-light.png`：页面贴边
- `qa-evidence/2026-12-09/assets-light.png`：页面贴边 + 空列 + 列截断
- `qa-evidence/2026-12-09/top-200-light.png`：200 条/页 + 右侧列不可达 + 空方向列
- `qa-evidence/2026-12-09/sessions-200-light.png`：200 条/页 + 右侧列不可达
- `qa-evidence/2026-12-09/search-results-light.png`：搜索菜单结果/空结果
- `qa-evidence/2026-12-09/search-results-dark.png`：搜索暗色
- `qa-evidence/2026-12-09/sidebar-collapsed-light.png`：侧边栏折叠
- `qa-evidence/2026-12-09/sidebar-collapsed-dark.png`：侧边栏折叠暗色

### 修复后

- `qa-evidence/2026-12-09/post-fix/session-structure-light.png` / `session-structure-dark.png`：plain 磁贴/暗色
- `qa-evidence/2026-12-09/post-fix/top-200-left.png` / `top-200-scrolled.png`：200 条/页与横向滚动
- `qa-evidence/2026-12-09/post-fix/sessions-200.png`：域名列移除后
- `qa-evidence/2026-12-09/post-fix/assets-light.png` / `domain-intel-light.png`：padding 与低填充列
- `qa-evidence/2026-12-09/post-fix/search-open.png` / `sidebar-expanded.png`：搜索与图标

测量原始数据见 `qa-evidence/2026-12-09/metrics-1440.json`、`metrics-viewports.json`、`tables-200-correct.json`、`dark-viewports.json`；关键数值已写入本报告。
