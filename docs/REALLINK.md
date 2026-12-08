# 真实链路验证（S7）

日期：2026-12-08；appdpi `c0596ca`（Linux x86_64 构建）；applog 本地 `:18080`，PG18。
数据：appdpi 仓库 `tests/appdpi-e2e.pcap`，规则包 `rules/panabit.rulepack`。

## 已验证

### 1. 真实 appdpi 输出入库

```sh
cd /path/to/panabit-appdpi
./appdpi capture --pcap tests/appdpi-e2e.pcap --rulepack rules/panabit.rulepack \
  --log-http 127.0.0.1:18080/v1/ingest --log-spool /tmp/appdpi-spool \
  --log-token test-token --log-gzip 1 --log-flow 1 --log-dns 1 --json
```

结果：applog 收到 flow/dns/meta 批次，`ingest_batches.status=ok`；3 条 flow 与 DNS 可查。
`--log-flow`/`--log-dns` 必须显式打开，否则只建 logx 不产生记录。

### 2. 断网 spool 补发

1. 停掉 applog。
2. 同一命令运行 appdpi：spool 留下 `meta/flow/dns-*.ndjson` 三个文件，进程正常退出。
3. 重启 applog，再运行 appdpi：spool 被清空，`ingest_batches` 新增 `ok` 批次，记录入库。

结论：appdpi 的 spool 在 applog 不可用时保留，恢复后补发；applog 只在事务提交后返回 2xx。

### 3. 采样标注

```sh
./appdpi capture ... --log-flow 1 --log-flow-sample 2
```

`devices.sampling` 落库为 `{"dns":1,"flow":2,"flow_min_bytes":0}`；查询接口据此返回
`sampled=true`，前端显示“采样”提示。

## 未完成 / 阻塞

### TLS 终止

appdpi 的 HTTP 外发**明确拒绝 `https://`**（`src/logx.c`：`没有 TLS 依赖，明确拒绝而不是明文发`），
且本机没有 nginx。因此“appdpi→nginx TLS→applog”不能在不改 appdpi（任务约束禁止）的前提下
直接完成。可选部署：

- **A（推荐，零改 appdpi）**：appdpi → 本机 stunnel（TLS 客户端）→ nginx `:443` TLS → applog；
- **B**：appdpi → nginx `:80`（仅可信内网/隧道）→ applog；
- **C**：给 appdpi 加 TLS 依赖（会改变 appdpi 契约，需另行决策）。

本轮没有 stunnel/nginx，TLS 段未验证。

### 在线抓包 / OpenWrt

未在真实 OpenWrt 网关上跑 `--iface`，也未验证“抓包不影响转发”；当前只有 pcap 离线回放。
这需要在目标设备上执行，属于环境依赖项。
