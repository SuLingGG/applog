# 后台管理排期

状态：P0 已完成，P1 存储/审计已完成，P1 令牌待做  
目标：在管理员头像弹窗增加“系统管理”入口，按 P0 → P1 → P2 实现可用的后台管理；不做假按钮，不重复已有分析页面。

## 0. 已完成的前置修复

| 项 | 结果 |
|---|---|
| 顶栏主题切换 | 仅保留亮色/暗色/自动三个按钮，三种布局共用 |
| 主题/布局设置面板 | `lay-setting`、`lay-panel` 及入口、事件、登录页开关已删除 |
| 表格高度 | 全局修复 `table-card` 的 flex/body 约束；域名情报、设备行为、资产、报表、保存视图、导出任务、异常中心、策略分析实测表体 > 500px |

验证：`pnpm typecheck`、`pnpm build`；CDP 实测三种布局主题按钮、刷新持久化、上述页面表体高度。

---

## 1. 页面与入口

头像弹窗：

```text
个人设置          /profile        所有用户
系统管理          /admin          仅 admin
退出系统
```

“系统管理”进入 `/admin`，使用左侧子导航或标签页：

```text
/admin                 系统概览
/admin/users           用户与权限
/admin/sources         接入与数据源
/admin/jobs            任务中心
/admin/storage         存储与保留
/admin/audit           审计日志
/admin/tokens          接入令牌
/admin/settings        系统设置（P2）
```

前端路由使用 `meta.roles: ["admin"]`；后端所有 `/api/v1/admin/*` 使用 admin guard。viewer 不显示入口，直接访问返回 404/403。

---

## 2. P0：最小可用管理端（已完成）

| ID | 任务 | 交付 | 验收 | 依赖 |
|---|---|---|---|---|
| A1 | 管理入口与路由 | 三套头像弹窗增加“系统管理”（仅 admin）；`/admin` 壳与子导航；`meta.roles` + 后端 guard | admin 可见/可进；viewer 不可见，直接访问被拒 | 无 |
| A2 | 用户与权限页 | 用户列表、创建、改角色、禁用、重置密码；最后管理员/自我禁用保护 | admin/viewer 增删改查；最后一个 admin 不能被降级/禁用；viewer 调用 403 | A1 |
| A3 | 系统概览 | 版本/build、启动时间、DB 大小、最后接入、死信、分区数、发送端数、任务状态 | 数据来自真实 API；异常状态可见；无数据不伪造 0 | A1 |
| A4 | 接入与数据源 | sender 列表、最后上报/滞后、规则库、采样率、capabilities、死信摘要（只读） | 与 `/devices`、`/quality` 一致；能看出字段缺失/能力声明 | A1 |
| A5 | 任务中心 | 报表任务、导出任务；状态/最近运行/错误；admin 可见全部；删除/清理 | admin 看到所有用户任务；viewer 只看自己的；越权删除 403 | A1 |
| A6 | 权限收口 | 报表/导出任务按 owner 过滤；写操作 admin/owner；用户接口 admin | viewer 不能看/删他人任务；接口测试覆盖 401/403 | A2/A5 |

### P0 后端接口

复用：

```text
GET/POST/PATCH /api/v1/users
GET /api/v1/devices
GET /api/v1/quality
GET /api/v1/reports
GET /api/v1/export/jobs
```

新增：

```text
GET /api/v1/admin/status     # 版本、uptime、DB、接入、分区、任务计数
GET /api/v1/admin/jobs       # 全部报表/导出任务（admin）
```

### P0 前端页面

```text
web/src/views/admin/index.vue           # 壳 + 概览
web/src/views/admin/users.vue
web/src/views/admin/sources.vue
web/src/views/admin/jobs.vue
web/src/api/admin.ts
```

### P0 验收命令

```sh
gofmt -l cmd internal
go vet ./...
go test ./...
APPLOG_TEST_DSN='postgres://applog@127.0.0.1:55432/applog_test?sslmode=disable' \
  go test ./internal/store/ -run Integration -v
cd web && pnpm typecheck && pnpm build
```

加一条 API 测试：viewer 访问 `/api/v1/admin/status` 返回 403；viewer 删除他人报表返回 403。

---

## 3. P1：治理能力（存储/审计已完成，令牌待做）

| ID | 任务 | 交付 | 验收 | 依赖 |
|---|---|---|---|---|
| B1 | 存储与保留 ✅ | 分区数/最老最新、DB 大小、保留天数、立即维护、死信清理入口 | 维护按钮二次确认；只删过期分区；操作有结果反馈 | A3 |
| B2 | 审计日志 ✅ | `audit_log` 表；登录成功/失败、用户变更、任务删除、维护操作；分页/筛选 | 关键操作可追溯；不记录密码/token 明文 | A2/A5 |
| B3 | 接入令牌（待做） | token 掩码、轮换、最近使用；兼容现有 `APPLOG_INGEST_TOKEN` | 旧 token 可配置为过渡；轮换后新 token 生效，旧 token 按策略失效 | A4 |
| B4 | 系统信息 | build、Go/PG 版本、时区、web/export 目录、配置来源 | 只读展示；不泄露密钥 | A3 |

### P1 迁移

```text
0010_audit_log.sql
0011_ingest_tokens.sql   # 仅 B3
```

### B1 注意

- `Maintain` 已有 `EnsurePartitions`/`DropOldPartitions`/`PurgeOldAggregates`；
- `CleanupExpired` 目前没有挂到维护循环，B1 一并处理；
- 维护接口必须 admin + 审计 + 二次确认。

---

## 4. P2：运行时配置（暂缓）

| ID | 任务 | 说明 |
|---|---|---|
| C1 | 运行时系统设置 | 保留期、token TTL、默认 webhook 等从环境变量迁到 DB；需要配置服务重构 |
| C2 | 通知/集成 | 全局 webhook、测试发送；先复用报表任务 |
| C3 | 数据字典 | apps/domains 只读查看；不直接编辑规则库 |

P2 不在本轮 goal 的完成条件内；先保证 P0/P1 的入口、权限、审计闭环。

---

## 5. 明确不做

- 设备资产编辑、策略/QoS、抓包、路由：属于 appdpi。
- URL/账号/NAT/威胁情报：applog 边界外。
- 备份/恢复按钮：只有文档流程，不做假按钮。
- 多租户、多节点、远程升级。

---

## 6. 执行顺序

```text
A1 管理壳
  → A2 用户 + 最后管理员保护
  → A3 概览
  → A4 数据源
  → A5 任务中心
  → A6 权限收口
  → B1 存储
  → B2 审计
  → B3 令牌
```

每个任务一个 feature 分支 + PR；前端/后端/文档/CHANGELOG 同批提交。

## 7. Goal 完成定义

- [x] 头像弹窗“系统管理”仅 admin 可见，三种布局一致；
- [x] `/admin` 概览、用户、数据源、任务中心可用；
- [x] viewer 越权访问被 403，报表/导出任务按 owner 隔离；
- [x] 最后一个 admin 不能被降级/禁用；
- [x] P1 存储、审计完成；令牌轮换仍待做；
- [x] `gofmt`/`go vet`/`go test`/集成测试/`pnpm typecheck`/`pnpm build` 全绿；
- [x] 文档、CHANGELOG、排期状态同步。

## 8. 当前结果

- P0：已完成（PR #22）。
- P1：存储与审计已完成（PR #23）；接入令牌轮换（B3）、系统信息来源（B4）待做。
- 主题/布局与表格高度前置修复：已完成（PR #21）。
- 后续若继续：先做 B3 令牌，再做 P2 运行时设置；不要先做不可生效的配置表单。
