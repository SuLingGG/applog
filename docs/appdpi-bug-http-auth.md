# appdpi 已知缺陷：HTTP Authorization 头缺少 CRLF

> 发现于 2026-12-08，appdpi 提交 `c0596ca`。
> 影响：启用 `--log-token` 时，applog 收到的是 `Bearer <token>Connection: close`，
> 任何严格校验 token 的服务端都会返回 401，appdpi 因此无限重试、spool 永远不排空。

## 证据

用 `nc -l -p 18082` 接收 appdpi 的真实请求（`--log-http http://127.0.0.1:18082/v1/ingest --log-token spool-token --log-gzip 1`）：

```text
POST /v1/ingest HTTP/1.1
Host: 127.0.0.1:18082
Content-Type: application/x-ndjson
Content-Length: 617
Content-Encoding: gzip
Authorization: Bearer spool-tokenConnection: close
```

`Authorization` 行与 `Connection` 行之间没有 `\r\n`，两行粘成了一行。

## 根因

`panabit-appdpi/src/logx.c` 拼 HTTP 头的格式串：

```c
"POST %s HTTP/1.1\r\n"
"Host: %s:%d\r\n"
"Content-Type: application/x-ndjson\r\n"
"Content-Length: %zu\r\n"
"%s%s%s"
"Connection: close\r\n\r\n",
...
gz ? "Content-Encoding: gzip\r\n" : "",
l->http_token[0] ? "Authorization: Bearer " : "",
l->http_token[0] ? l->http_token : "");
```

token 后面没有 `"\r\n"`。`gz` 分支自带 CRLF，所以不带 token 时一切正常；
一旦配置 token 就必然复现。

## 影响

- appdpi 侧：`status.json` 的 `log.http` 会持续出现发送失败，spool 增长。
- applog 侧：401；按设计不会 ACK，所以不会丢数据，但永远补发不成功。

## applog 的兼容处理

`internal/ingest/handler.go` 的 `normalizeToken`：如果 Authorization 值以
`Connection: close` / `Connection: keep-alive` 结尾，剥掉这一段再比较 token。
这不会放宽安全性（仍要求完整 token），且上游修复后可删除。

## 上游最小修复（建议，尚未应用到 appdpi）

```diff
-                          l->http_token[0] ? "Authorization: Bearer " : "",
-                          l->http_token[0] ? l->http_token : "");
+                          l->http_token[0] ? "Authorization: Bearer " : "",
+                          l->http_token[0] ? l->http_token : "",
+                          l->http_token[0] ? "\r\n" : "");
```

或在 token 格式化时直接补 `\r\n`。改完需要重新构建并部署 appdpi；
本仓库按“appdpi 只读”的约定不直接修改它。
