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

### 3. nginx 反向代理链路

本机 nginx 1.30.8，`127.0.0.1:18081` 明文反代 `127.0.0.1:18080`：

```nginx
server {
    listen 127.0.0.1:18081;
    client_max_body_size 64m;
    location / { proxy_pass http://127.0.0.1:18080; proxy_request_buffering off; }
}
```

appdpi 改为 `--log-http 127.0.0.1:18081/v1/ingest`：批次 `ok`，flow/dns 入库。
再次停 applog（nginx 保持运行）：appdpi 在 spool 留下 3 个 ndjson；重启后补发清空。

### 4. 策略命中 traffic

用 appdpi 临时 persist 目录建 policy 99（deny + log），构造内网→1.1.1.1:80 的 pcap，
以 `--block-mode none` 回放。appdpi 判定命中并写出 traffic，applog 入库 2 条
`traffic_events`（`kind=pktdrop, policy_id=99, mode=dryrun`）。

### 5. 采样标注

```sh
./appdpi capture ... --log-flow 1 --log-flow-sample 2
```

`devices.sampling` 落库为 `{"dns":1,"flow":2,"flow_min_bytes":0}`；查询接口据此返回
`sampled=true`，前端显示“采样”提示。

## 未完成 / 阻塞

### TLS 终止

appdpi 的 HTTP 外发**明确拒绝 `https://`**（`src/logx.c`：`没有 TLS 依赖，明确拒绝而不是明文发`）。
经确认采用 **B：可信内网 nginx 明文反代**，不加密 appdpi→nginx 段；appdpi 契约不变。
若后续需要跨公网，应在本机加 stunnel 或在 nginx 前加 TLS 客户端，而不是给 appdpi 加依赖。

本轮验证的是明文链路；TLS 段按 B 明确不做。

## 8 类记录覆盖

- 在线 `enp2s0`：meta / ip / app / domain / peer / flow
- pcap：dns
- policy + pcap：traffic
- 因此 8 类均由真实 appdpi 路径验证；traffic 仅在策略命中时产生。

### OpenWrt 实机（ImmortalWrt 25.12.2 / appdpi 1.0.0）

目标网关 `192.168.123.1`，采集口 `eth0`，appdpi 只读运行；applog 在 `192.168.123.201:18080`。
通过 UCI 打开日志外发（原配置备份在网关 `/tmp/appdpi-log-before.txt`）：

```sh
uci set appdpi.log.ip=15
uci set appdpi.log.app=15
uci set appdpi.log.domain=15
uci set appdpi.log.peer=15
uci set appdpi.log.dns=1
uci set appdpi.log.flow=1
uci set appdpi.log.http=192.168.123.201:18080/v1/ingest
uci set appdpi.log.spool=/tmp/appdpi-spool
uci set appdpi.log.token=test-token
uci set appdpi.log.gzip=1
uci commit appdpi
/etc/init.d/appdpi restart
```

> 排障：applog 必须监听局域网可达地址（如 `-listen :18080` 或 `APPLOG_LISTEN=0.0.0.0:18080`）。
> 若只监听 `127.0.0.1:18080`，网关侧会 connect refused，appdpi 将批次积压在 `/tmp/appdpi-spool`；
> 恢复监听后 spool 会自动补发，无需重建规则或改 token。

重启后 applog 收到 sender `f92cb4469ec4` 的 meta/ip/app/domain/peer/flow/dns 批次，
`ingest_batches.status=ok`；资产表有真实 MAC/网桥/当前速率，flow 有 `ifname=eth0`。
未改动防火墙/转发规则（`block.mode=none`，仅记录不丢包）。如需恢复：

```sh
uci restore < /tmp/appdpi-log-before.txt   # 网关重启后备份会丢，可手动把 log.* 设回 0
/etc/init.d/appdpi restart
```

traffic 未在网关上触发（没有命中记录规则）；由本机临时 policy 99 + pcap 验证。
