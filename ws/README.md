# fengling-ws

风铃分享库的 WebSocket 消息服务（B 方案）。替换 goapi 里没有源码的 `/ws`，负责：

- 连接鉴权（`sessions` / `users.token`）
- `hello` 游标、15 秒业务心跳、ping/pong
- `send` → 转发 PHP `pm_send` / `social_send`，返回 `ack`
- **事件驱动 fanout**：消息写库后立即推送，不再 500ms 轮询 MySQL
  - WS 自己发送的消息：`forwardSend` 成功后按 ack id 读取该行并 fanout
  - HTTP/PHP 等其他写入方：`POST /internal/publish` 通知 Hub
- `read` 已读回执（写 `social_pm_reads` / `social_reads`）
- `typing` 输入中（只走内存，不落库）
- `recall` 撤回事件（群成员 / 私聊双方，见 `kind=recall`）

## 运行

```bash
export FENGLING_WS_ADDR=127.0.0.1:9101
export FENGLING_DB_DSN='user:pass@tcp(127.0.0.1:3306)/flfxk?parseTime=true&charset=utf8mb4'
export FENGLING_API_BASE='http://127.0.0.1:9845/api.php'
export FENGLING_WS_NOTIFY_TOKEN='CHANGE_ME'   # 内部 publish 共享密钥
go run .
```

健康检查：`GET /healthz`。

## 事件发布（不再轮询）

写入方在 INSERT 成功后调用一次：

```bash
curl -fsS -X POST http://127.0.0.1:9101/internal/publish \
  -H 'Content-Type: application/json' \
  -H "X-Notify-Token: $FENGLING_WS_NOTIFY_TOKEN" \
  -d '{"kind":"group","id":12345}'
# kind=pm 时 id 是 social_pm_messages.id
```

撤回用 `kind=recall`，`group_id` 与 `conv_id` 二选一，`user_id` 是操作人：

```bash
-d '{"kind":"recall","id":12345,"group_id":3,"user_id":1}'
-d '{"kind":"recall","id":12345,"conv_id":1,"user_id":1}'
```

撤回只推给有权看到该消息的人（当前群成员 / 私聊双方），不广播全站，也不改游标。

Hub 按 id 读一行、校验未撤回，然后 fanout；同一连接用游标去重，重复通知不会重复推送。
`FENGLING_WS_NOTIFY_TOKEN` 为空时该端点返回 503，只有 WS 发送的消息会实时推送。
端点只应绑定 loopback，nginx 不要暴露它。

## 已知限制

- **单实例内存 Hub**：多实例之间不共享连接；水平扩展需要 Redis Pub/Sub 或粘性网关，
  B2 不解决。
- **不再有断线重放**：旧版轮询会从客户端游标补齐断线期间消息，现在没有。客户端重连后
  必须通过 `pm_messages` / `social_messages` 拉历史。`hello` 里的游标仅保留协议兼容。
- **HTTP 写入方必须主动通知**：在 `api.php` 接入 `/internal/publish`（B4）之前，只有经
  WS 网关发送的消息会实时到达，直接走 HTTP `social_send` / `pm_send` 的消息不会推送。
  这是事件驱动的必要代价，上线前必须接好写入方。
- SSE 已废弃：Go API 的 `action=stream` 返回 410 并指向 WS。

## 协议

客户端连接：`ws://host/ws?pm_id=0&group_id=0`，`Authorization: Bearer <token>`。

```json
{"type":"hello","data":{"user_id":1,"server_time":0,"heartbeat_sec":15,"cursor":{"pm_id":0,"group_id":0}}}
{"type":"send","data":{"client_msg_id":"uuid","to_user":2,"content":"hi"}}
{"type":"send","data":{"client_msg_id":"uuid","group_id":3,"content":"hi","at":[2],"quote_id":0}}
{"type":"ack","data":{"client_msg_id":"uuid","id":10,"conv_id":1,"created_at":"..."}}
{"type":"read","data":{"conv_id":1,"last_read_id":10}}
{"type":"typing","data":{"conv_id":1}}
{"type":"recall","data":{"message_id":10,"group_id":3,"user_id":1}}
{"type":"recall","data":{"message_id":10,"conv_id":1,"user_id":2}}
{"type":"ping","data":{}}
{"type":"error","code":401,"msg":"登录已失效"}
```

推送帧 `pm` / `group` 的字段与旧 SSE 完全一致，客户端解析不用改。

## 部署

```bash
go build -trimpath -ldflags "-s -w" -o fengling-ws .
install -m 755 fengling-ws /opt/fengling/fengling-ws
install -m 644 deploy/fengling-ws.service /etc/systemd/system/
install -m 600 deploy/ws.env.example /etc/fengling/ws.env   # 填 DSN
systemctl daemon-reload && systemctl enable --now fengling-ws
curl -fsS http://127.0.0.1:9101/healthz
```

nginx 把 `/ws` 从 9100 改到 9101，配置见 `deploy/nginx-ws.conf`；切换前保留旧 SSE，客户端全部升级后再下线。
