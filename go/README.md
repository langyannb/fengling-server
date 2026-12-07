# 风铃分享库 Go API（B2 地基）

与旧 PHP 后端并行运行的新 Go 服务。PHP 的 `api.php`、`ws/` 之外的 PHP 文件都没有改；
`ws/` 的实时层按新决定改成了事件驱动（见 `../ws/README.md`）。

## 状态

- **140 / 140 个 action 已实现**（`internal/httpapi/actions.go`，由 OpenAPI 生成）。
- 启动日志打印 `"implemented":140,"total":140`；不再有任何 501 桩。
- 覆盖：认证/账号 12 个（B2/B4 + reset_password），内容 20 个（B3/B13），群聊 15 个（B5），私聊 5 个（B6），
  抽奖/通知 6 个（B7），上传 5 个（B8），后台群/消息/私聊/标签 19 个（B9），后台抽奖 15 个（B10），
  基础写操作 20 个（B11），播放器 8 个 + UC 7 个（B12），后台用户/视频/审核 11 个（B13）。
- `stream` 不再做 SSE：固定返回 `HTTP 410 + code 410`，msg 指向
  `FENGLING_WS_URL`。实时消息全部走 `../ws/` 的 WebSocket。

## 目录

```
go/
├── cmd/server/main.go            启动、slog、store 选择、优雅退出
├── internal/config/              纯环境变量配置
├── internal/httpapi/
│   ├── actions.go                140 个 ActionSpec（从 OpenAPI 生成）
│   ├── registry.go               注册表 + 501 桩
│   ├── server.go                 统一入口、鉴权、请求 ID、panic、限流、CORS
│   ├── envelope.go               {code,msg,data} / {code,msg}
│   ├── params.go                 JSON body > POST form > query（同 param()）
│   ├── context.go                handler 上下文
│   └── errors.go                 code 1 落 HTTP 400 的规则
├── internal/auth/                token、bcrypt、校验规则、图形验证码
├── internal/store/               Store + ContentStore + ProfileStore 接口、MySQL/内存实现
├── internal/handler/auth/        7 个认证 action
├── internal/handler/content/     14 个公开只读内容 action（B3）
├── internal/handler/account/     5 个账号资料 action（B4）
├── internal/handler/social/      15 个群聊 action（B5，上传除外）
├── internal/handler/pm/          5 个私聊 action（B6）
├── internal/handler/lottery/     3 个抽奖 action（B7）
├── internal/handler/notification/ 3 个通知 action（B7）
├── internal/handler/upload/      5 个 multipart 上传 action（B8）
├── internal/handler/admin/       19 个后台群/消息/私聊/标签 action（B9）
├── internal/handler/adminlottery/ 15 个后台抽奖 action（B10）
├── internal/handler/contentwrite/ 18 个基础写 action（B11）
├── internal/handler/adminusers/   3 个后台用户 action（B13）
├── internal/handler/adminvideo/   4 个后台视频 action（B13）
├── internal/handler/player/      8 个球球号查询/上报 action（B12）
├── internal/handler/uc/          7 个 UC 网盘 action（B12）
├── internal/safehttp/            出站请求 SSRF 防护（IP 级校验）
├── internal/s3/                  手写 SigV4 PUT（无 AWS SDK）
├── internal/notify/              群消息/私聊写库后 POST ws /internal/publish
├── internal/handler/realtime/    stream 的 410 弃用响应
├── internal/mailer/              SMTP 验证码邮件
├── internal/migrate/             baseline 加载器（不连库）
│   └── migrations/               0001_init / 0002_align_production / 0003_app_comments（各 .up/.down）
├── config.example.env
└── README.md
```

## 构建与测试

要求 Go 1.24+。

```bash
cd fengling-server/go
go build ./...
go test ./...
```

本机实测（Go 1.27.4 linux/arm64）两个命令均通过。默认不连 MySQL；设置了
`FENGLING_TEST_DSN` 才会跑真库用例，未设置时 `store` 包里的 live 测试全部 skip。

### 真库测试（本地 MariaDB/MySQL）

```bash
# 一次性：初始化数据目录并启动（端口 3307，避免和系统实例冲突）
mkdir -p /tmp/opencode/mysql-data
mariadb-install-db --user=root --datadir=/tmp/opencode/mysql-data \
  --auth-root-authentication-method=normal --skip-test-db
mariadbd --user=root --datadir=/tmp/opencode/mysql-data \
  --socket=/tmp/opencode/mysql.sock --port=3307 --bind-address=127.0.0.1 &

mariadb --socket=/tmp/opencode/mysql.sock -uroot -e "
  CREATE DATABASE fengling_test CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
  CREATE USER 'feng'@'127.0.0.1' IDENTIFIED BY 'feng';
  GRANT ALL ON fengling_test.* TO 'feng'@'127.0.0.1';"

# 测试会 DROP 该库里的所有表并按版本重跑全部 up 迁移（库名必须以 _test 结尾）
export FENGLING_TEST_DSN='feng:feng@tcp(127.0.0.1:3307)/fengling_test?charset=utf8mb4&loc=Local'
go test ./internal/store/ -count=1 -v
```

`FENGLING_TEST_DSN` **不能带 `parseTime=true`**：所有模型都按 PHP 契约把 DATETIME
读成 `YYYY-MM-DD HH:MM:SS` 字符串，`parseTime=true` 会变成 RFC3339 并改变接口输出；
`OpenMySQL` 会直接拒绝这种 DSN。要复现 MySQL 的严格分组模式，可在 DSN 追加
`&sql_mode=%27ONLY_FULL_GROUP_BY%2CSTRICT_TRANS_TABLES%2CERROR_FOR_DIVISION_BY_ZERO%2CNO_ENGINE_SUBSTITUTION%27`。

### Handler 端到端真库测试

同一个 `FENGLING_TEST_DSN` 也门控 `internal/httpapi/*_live_test.go`：用真实 MySQL store
构造 Registry，`httptest.NewServer` 起完整 HTTP 服务，对全部 140 个 action 发请求
（成功路径、参数错误、无 token、普通用户访问 admin）。登录态由真实 `login` 产生，
没有手造 token；上传类打到本地 S3 替身。未设置 DSN 时这些测试全部 skip。

`store` 与 `httpapi` 两个包的 live 测试共享同一个库，它们用 MySQL 的
`GET_LOCK('fengling_live_schema')` 串行化 schema 重置，因此 `go test ./...` 带 DSN
直接并行跑也安全。


## 启动

```bash
cd fengling-server/go
cp config.example.env /tmp/fengling.env   # 只改本地副本，不要提交真实值

set -a; . /tmp/fengling.env; set +a
go run ./cmd/server
```

没有 MySQL 时可以先用内存模式（重启即丢数据，仅用于联调）：

```bash
FENGLING_STORE=memory FENGLING_ADDR=127.0.0.1:8080 go run ./cmd/server
curl -s 'http://127.0.0.1:8080/api.php?action=captcha' | head -c 120
curl -s 'http://127.0.0.1:8080/healthz'   # {"ok":true,"version":"a8c5813"}
```

### 环境变量

| 变量 | 默认 | 说明 |
|---|---|---|
| `FENGLING_ADDR` | `:8080` | 监听地址；生产建议 `127.0.0.1:8080` |
| `FENGLING_STORE` | `memory` | `memory` / `mysql` |
| `FENGLING_DB_DSN` | 空 | `FENGLING_STORE=mysql` 时必填 |
| `FENGLING_CORS_ORIGINS` | 空 | 逗号分隔的精确 origin；空 = 不发 CORS 头 |
| `FENGLING_RATE_LIMIT_PER_MINUTE` | `240` | 每 IP 每分钟请求数；`0` 关闭 |
| `FENGLING_CLIENT_IP_HEADER` | `X-Real-IP` | 由 nginx 覆盖写入 |
| `FENGLING_LOG_LEVEL` | `info` | `debug/info/warn/error` |
| `FENGLING_WS_URL` | `ws://127.0.0.1:9101/ws` | `stream` 410 文案里的 WS 地址 |
| `FENGLING_WS_NOTIFY_URL` | 空 | ws `/internal/publish` 完整 URL；空则跳过群消息推送 |
| `FENGLING_WS_NOTIFY_TOKEN` | 空 | `/internal/publish` 的 `X-Notify-Token`；任一为空都会在启动时 warning |
| `FENGLING_S3_ENDPOINT` | 空 | S3 端点（path-style）；缺失则上传返回 500 |
| `FENGLING_S3_BUCKET` | 空 | 存储桶 |
| `FENGLING_S3_REGION` | 空 | SigV4 区域 |
| `FENGLING_S3_ACCESS_KEY` | 空 | Access Key |
| `FENGLING_S3_SECRET_KEY` | 空 | Secret Key |
| `FENGLING_S3_PUBLIC_URL` | 空 | 公共读地址，也是 `chat/` 前缀的来源 |
| `FENGLING_SMTP_HOST` | 空 | 为空时 `send_code` 返回“邮件发送失败” |
| `FENGLING_SMTP_PORT` | `587` | 465 走隐式 TLS，其他走 STARTTLS |
| `FENGLING_SMTP_USER/PASS/FROM` | 空 | SMTP 凭据 |

`config.example.env` 里没有任何真实密钥或生产地址。

## 与 PHP 并存（nginx 建议模板，不改线上配置）

只把已实现的 action 切到 Go，其余继续走 PHP-FPM。用 `rewrite ... last` 而不是在
`if` 里直接 `fastcgi_pass`，避免 nginx 的 `if` 陷阱：

```nginx
location = /api.php {
    if ($arg_action ~ ^(login|register|reset_password|send_code|user_me|logout|captcha|stream)$) {
        rewrite ^ /__go_api last;
    }

    include fastcgi_params;
    fastcgi_param SCRIPT_FILENAME $document_root/api.php;
    fastcgi_pass unix:/run/php/php8.3-fpm.sock;
}

location = /__go_api {
    internal;
    proxy_pass http://127.0.0.1:8080/api.php;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Request-Id $request_id;
}
```

- `$arg_action` 就是 `?action=`；`rewrite ... last` 会保留原 query。
- 提前只想灰度 `captcha` 也可以，把正则改小即可。
- 不要给 `/internal/publish`（属于 ws 服务）配公网 location。

## 契约兼容点

以 `openapi/CONTRACT-NOTES.md` 为准，已实现的细节：

- 成功：`{"code":0,"msg":"","data":...}`，msg 是空串；`data` 即使为 `null` 也存在。
- 失败：只有 `{"code":..,"msg":".."}`，没有 `data`。
- `code` 不在 400–599 时 HTTP 固定 400（所以参数错误是 `HTTP 400 + code 1`）；
  401/403/404/429/500/501/410 的 HTTP 与 code 相同。
- 未知 action：`HTTP 404 + code 404 + msg 未知操作: <action>`。
- 未实现的 action 会返回 `HTTP 501 + code 501`；当前 140 个 action 已全部实现，该分支只剩注册表兜底。
- 鉴权：优先 `Authorization: Bearer <token>`，并兼容 query/body 的 `token`（同
  `current_user()`）；普通登录接口缺 token 返回 401 `登录已失效`，admin 接口完全没带
  token 返回 401 `未登录`，非管理员 403 `没有权限, 仅管理员可操作`。
- **`logout` 只看 body/query 的 `token`，不解析 Authorization**。
- token 是 32 字节随机数的 64 位小写 hex；密码用 bcrypt（cost 12，兼容 PHP 已存哈希）。
- `login` 支持用户名或邮箱；`register` 校验顺序与文案照 PHP。
- `send_code`：图形验证码一次性、先消费再比较；60 秒/邮箱/日 10 条/IP 小时 20 条限流。
- `reset_password`：消费 `purpose=reset` 验证码；**同一事务**内标记验证码已用、改密码、
  清空 `users.token`、删除该用户全部 `sessions`（所有设备登出）。任一步失败整体回滚，
  验证码保持可用，可直接用同一验证码重试。同一邮箱 10 分钟内验证码错误累计 5 次后锁定，
  需重新获取验证码。
- 时间以数据库/本地 `Asia/Shanghai` 视角返回 `YYYY-MM-DD HH:MM:SS` 字符串。

## 内容域（B3）

- `categories`、`apps`、`banners`、`contributors`、`contributor_apps` 的 `data` 是**顶层数组**。
- `apps` / `app_detail` 的 `contributor_qq` 只在管理员响应里存在；`include_inactive=1`
  也只对管理员生效。
- `version` 没有 `latest_version` 行时 `force_update` / `size_mb` / `release_date` 为 `null`，
  `version` 默认 `1.0.0`、`update_mode` 默认 `internal`。
- `crash_report` 的 `stack 为空` 与 `harm_report` 的 `请填写哪里被和谐了` 是 **code 400**，
  不是参数错误的 code 1；`harm_report` 还复刻了同 IP 60 秒 / 同 IP+app 10 分钟限流（429）。
- `link_click` 记录 `clicks` 行并给 `apps.download_count + 1`。SQL 全部参数化。
- `stats` 是管理员接口（PHP `require_admin()`）：`paths/base.yaml` 已补 `x-admin: true`，
  `ActionSpec.Admin=true`，缺失 token 返回 401 `未登录`，普通用户 403。此前生成表误标为
  `Admin:false` 的契约错误已更正。

## 账号资料域（B4）

- `user_update` 只更新显式提交的字段；`nickname` 不能为空、`bio`/`avatar` 传空串会**清空**
  （与 `admin_user_save` 的“空串沿用旧值”不同）。
- `user_password` 校验旧密码与 6 位下限；**只改 `users.password`，不删除 sessions**，
  所以旧 token 继续有效（与 PHP 一致）。
- `user_profile` 游客可读；登录后返回 `is_me/can_chat/same_groups/conv_id`；`group_id>0`
  时 `muted` 看该群（群禁言优先于全站禁言），`global_*` 始终看全站。
- `email_verify_send` / `email_verify` 与 B2 的 `send_code` 一致：图形验证码先消费再比较，
  验证码 `tries>=5` 作废，验证码先消费再查邮箱占用；QQ 邮箱在头像为空时自动补 QQ 头像。

## 群聊域（B5）

- 读取接口（`social_groups`、`social_group`、`social_messages` 需登录、`social_group_members`、
  `social_group_images`）不校验群成员，游客可预览；写操作才校验加入/禁言/全体禁言。
- `social_messages` 的 `around_id` 是「目标前后各 `max(5, floor(limit/2))` 条」，
  与 `pm_messages` 的「只取 `id<=around` 的最近 limit 条」不同；`has_more_before` 是 bool。
- `social_send`：非管理员必须先加入群；发送顺序为「幂等 → 群 → 成员 → 全体禁言 → 个人禁言 →
  内容/媒体校验 → 2 秒限速」。
- `client_msg_id` 幂等复用基线已有的 `ws_client_msgs`（`user_id + client_msg_id`），
  因为基线 `social_messages` 没有 `client_msg_id` 列；PHP 只在列存在时启用该幂等。
- `social_send` 成功写库后 POST `FENGLING_WS_NOTIFY_URL`（`X-Notify-Token`，
  body `{"kind":"group","id":<msgid>}`）；未配置或上游失败只记 warning，不影响发送结果。
- 通知按 P0 补丁行为**只发给群成员**：`@所有人`/`@单人`/普通新消息/群公告都不再发给非成员；
  普通新消息跳过免打扰与已被 @ 的人，公告不受免打扰影响。

## 私聊域（B6）

- `pm_messages` 的 `around_id` 只取 `id <= around_id` 的最近 `limit` 条（与 `social_messages`
  前后各取一半不同）；`has_more_before` 在私聊是 **int 0/1**，不是 bool。
- 没有 `conv_id`/`user_id` 或找不到已有会话时不是错误：HTTP 200，`conv_id:0, other:null, list:[]`。
- `pm_conversations` 固定最多 200 条，按 `last_message_id DESC, id DESC`，无分页参数。
- `pm_send` 支持 `to_user` 或 `conv_id`；图片/视频前缀、消息长度、2 秒全局限速与 PHP 一致。
- `pm_send` 成功写库后 POST ws `/internal/publish`（`{"kind":"pm","id":<msgid>}`），
  并给接收方 `notify_merge` 一条 `pm:<conv>:<mid>` 通知。
- `client_msg_id` 幂等沿用 `ws_client_msgs`（`conv_id > 0`）；与群聊共用同一张表。
- `user_profile.conv_id` 复用同一 `FindConversationID`（min/max 用户对、`create=false`），
  与私聊会话表一致，未重写。

## 抽奖 / 通知域（B7）

- `per_user_limit=0` 是 **0 次**，不是不限；`daily_limit` / `week_limit` / `daily_total_limit`
  的 0 才是不限（返回 -1）。
- 奖项 `weight<=0` 展示和抽奖都按 100 处理。
- `lottery_draw` 在事务里锁 `settings.lottery_config` 行和用户行，重新核对每日/每周/总次数与
  全站每日上限后再发卡密；卡密用 `UPDATE ... WHERE user_id = 0` 条件更新。内存 store 用单锁，
  并发测试证明 `per_user_limit=1` 时只成功 1 次。
- 中奖按 `notify_winner` 写入 `type=lottery` 通知；卡密仍受 `lottery_codes.uk_code` 全表唯一约束。
- `notifications` 分页 `page_size` 1–50；`total` 受 `unread_only` 影响，`unread` 始终是全量未读，
  `unread_by_type` 只含未读类型的 `{type: count}` 对象。
- `notification_read` 支持单条与 `all=1`；单条只改自己的行。
- `notification_delete` 只删自己的（`WHERE id AND user_id`），不存在/他人 id 返回成功但不删。

## 上传域（B8）

- 5 个上传全部按内容校验：JPEG/PNG/GIF/WebP 魔数 + `DecodeConfig`，MP4/MOV 的 `ftyp`，
  MKV/WebM 的 EBML DocType，APK 用 `archive/zip` 并要求 `AndroidManifest.xml`。
  文件扩展名与检测结果不符、声明的 `Content-Type` 与实际不符都会被拒绝。
- 对象 key 完全由服务端生成（目录 + 时间 + 随机串 + 检测出的扩展名），文件名只用于校验。
- 图片压到 1600/512 宽（JPEG quality 80/90，PNG 重编码）；WebP 无编码器、GIF 会丢动画，
  这两类保留原图。压缩失败回退原图并写 warn。
- `upload_apk` 的 key 改为 `apk/fengling_<Ymd_His>_<8hex>.apk`，同秒上传不再互相覆盖。
- S3 是手写 SigV4 PUT（`internal/s3`），配置六项全部来自环境变量；缺任一项启动 warning，
  上传返回 HTTP 500 `对象存储未配置 (...)`，不会 panic。
- 群聊/私聊的 `chat/` 前缀改为读取 `FENGLING_S3_PUBLIC_URL + '/chat/'`，未配置时回退旧生产域名。

## 后台域（一）（B9）

实现 19 个管理员 action：群组/群成员/群消息、通知下发与列表、私聊管理、用户标签。

**刻意偏离旧 PHP 的危险默认值：**

- `admin_notification_delete`：PHP 在 `id<=0` 时清空全站通知。Go 改为：只有显式 `all=1` 才清空；
  `id<=0`（且没有 `all=1`）返回 400 `参数错误`，**一行都不删**。
- `admin_social_message_clear`：PHP 不传参数时清空全部群消息。Go 要求显式提供
  `group_id>0` 或非空 `keyword`，两者都没有返回 400，**一行都不删**。
- `admin_group_save` 更新：PHP 会用量默认值覆盖未提交的 `icon/description/sort_order/is_active`。
  Go 改为只更新显式提交的字段（`name/notice` 也不再用隐式默认值）；新建时仍补齐默认值。
- 以上三项均有测试证明缺参/`id<=0` 时数据行数不变。
- `admin_group_save` 的 `icon_file` 复用上传域的魔数/解压校验、256 宽压缩和手写 SigV4。
- 后台群列表的 `message_count` 统计全部消息（含已撤回），与公开列表的“未撤回”口径不同。

## 后台抽奖域（B10）

- `admin_lottery_codes_delete`：**修正 PHP 的 status bug**。PHP 除 `all` 外一律删未使用，传 `used`
  也删未使用；Go 要求 `status` 显式为 `all/used/unused`，缺参/非法值 400。`used` 只删已使用卡密，
  `unused` 只删未使用，`all`（必须 `prize_id>0`）连中奖记录一起删。
- `admin_lottery_activity_reset`：必须显式 `confirm=1`；事务内执行 quota/daily/activity，
  activity 可退卡密、删中奖记录和 `type=lottery` 通知。缺 confirm 一行不动。
- `admin_lottery_quota_reset_all`：批量重置全部用户额度，必须显式 `confirm=1`。
- `admin_lottery_prize_delete`：已有中奖记录拒绝；否则事务删卡密+奖项。
- `admin_lottery_codes_import`：行格式 `^[A-Za-z0-9_\-]{6,64}$`；文件内重复、库内重复都计
  duplicate，非法格式计 invalid，重复不会让整批失败；MySQL 每 500 行分批 `INSERT IGNORE`。
- `admin_lottery_config_set`：未提交字段沿用旧值；`per_user_limit=0` 原样保存为 0（0 次），
  `weight=0` 奖项也原样保存（读取/抽奖时按 100 解释），不做“顺手修正”。
- `admin_lottery_window_preview` 只读，返回窗口状态 + `daily_total_left/limit`。
- `admin_lottery_draws` 支持 `prize_id/keyword` 筛选，keyword 匹配 code/username/nickname。

## 基础写操作域（B11）

实现分类/软件/链接/轮播/配置/投稿人 18 个写 action。

**级联与孤儿处理（相对 PHP 的刻意收紧）：**

- `category_delete`：PHP 把子分类提升为顶级，但被删分类下的 apps 会留下 `category_id` 指向不存在行；
  Go 在事务里提升子分类，并把 `apps.category_id` 置 NULL。
- `app_delete`：PHP 只删 apps + pan_links；Go 事务内删除该 app 的 clicks 和 pan_links，
  把子软件的 `pack_id` 置 NULL，把 banner 的 `app_id` 置 NULL，再删 app。
- `link_delete`：Go 事务内先删该链接的 clicks，再删 pan_links（PHP 留下孤儿 clicks）。
- `contributor_delete`：Go 事务内先把 `apps.contributor_qq` 为该作者 QQ 的清空，再删 contributor
  （PHP 会留下指向不存在投稿人的 contributor_qq）。

**其它校验 / 修正：**

- `category_create/update`：name 非空、≤50、UNIQUE 冲突返回 `分类名已存在`；父分类必须存在。
- `app_create/update`：name 非空、≤100；`category_id>0` 必须存在；`pack_id>0` 必须存在；
  `screenshots` 必须是 JSON 字符串数组、最多 20 条、单条 ≤500 字，服务端存规范化 JSON；
  `release_date` 校验 YYYY-MM-DD；`new_flag=1/0` 分别标新 3 天/立即取消。
- app 更新只写显式字段；`category_id=0`/`pack_id=0` 清为 NULL，`release_date=""` 清空。
- `link_create/update`：app 必须存在；url 必须 http(s)；`pan_type` 白名单
  `uc/quark/baidu/ali/other`；label/password ≤50。
- `banner_create/update`：`app_id>0` 必须存在；非空 url 必须 http(s)；title ≤100。
- `version_update`：完整替换 `latest_version`，未提交字段回默认；url http(s)、update_mode
  `internal/external`、release_date YYYY-MM-DD。**未实现 PHP 的 S3 HEAD 自动取 size_mb**，未填按 0。
- `about_config_set` / `notice_set`：完整替换对应 settings 行，未提交字段存空串/默认值，
  因此能真正清空；`notice_set.mode` 仍不校验（同 PHP）。
- 链接 `(app_id, pan_type)` **没有唯一约束**，与 schema/PHP 一致，重复链接允许存在。
- 所有物理删除的 `id<=0` 一律 400（PHP 对部分删除没有该守卫）。
- `category/app/banner/link/version/about` 的生成表 `ActionSpec.Admin` 原为 false，已改为 true
  （OpenAPI 生成遗漏；`openapi/` 文件未改）。

## 软件评论（comments）

实现 4 个 action：`comments`（公开分页）、`comment_add` / `comment_delete`（登录）、
`comment_admin_list`（管理员审核）。

- **一条 / 人 / app**：`app_comments.uk_app_user(app_id, user_id)` 唯一键 + `INSERT .. ON DUPLICATE KEY UPDATE`
  实现 UPSERT。**这是原设计 DDL 之外补的唯一键**：只靠 `idx_app`/`idx_user` 并发提交会写出重复行。
- 编辑评论会覆盖 content/rating、取消软删除，并刷新 `created_at`；`created_at` 因此是
  「最后一次提交时间」，同时是 60 秒限频的判据（`NOW() - INTERVAL 60 SECOND`，按 user_id，跨 app）。
  超限 `HTTP 429 + code 429`。
- `comments`：`{list,total,avg_rating,my_comment}`；`avg_rating` 只统计 rating 非空且未删除的评论
  （SQL `ROUND(AVG,1)`，没有评分时 0）；`my_comment` 未登录为 `null`。
  `nickname` 回退 username，用户/软件行被删时是空串（LEFT JOIN），不报错。
- `comment_add` 校验顺序：`app_id` → 软件存在 → content 非空/≤1000（去首尾空白）→ rating 1-5 →
  限频。**不做敏感词过滤**（没有词库）。成功返回 `{id}`。
- `comment_delete`：本人或管理员；软删除；未登录 401、他人评论 403、不存在 400，成功 `data=null`。
- `comment_admin_list`：含已删除行（`is_deleted`），返回 `app_name`，支持 `app_id` / `keyword`
  （content、nickname、username）；page_size 上限 100。
- 未做：图片评论、回复嵌套、点赞、举报。

## 播放器 / UC 域（B12）

**player_query 的 SSRF 防护**（`internal/safehttp`）：

- 只允许 `http`/`https`；URL 在发出前先过 `CheckURL`。
- 真正的拦截在 `net.Dialer.Control`：DNS 解析后、建立连接前拿到目标 IP，
  `BlockedIP` 拒绝回环、私网（10/8、172.16/12、192.168/16、fc00::/7）、链路本地
  （169.254/16、fe80::/10）、未指定、组播、CGNAT（100.64/10）以及 IPv4-mapped 形式。
  每次连接（含重定向后的新 host）都重新校验，DNS rebinding 也拦得住。
- 重定向最多 5 次且每次都重新过 `CheckURL`；player 上游总超时 6 秒、响应体上限 1MB。
- `admin_player_api_set` 保存前也做同一套校验：IP 字面量直接判定，域名解析后若全部为
  内网地址则拒绝；解析失败仍允许保存（请求时 dialer 仍会拒绝）。
- 管理端没有开放内网白名单；确有内网上游需求时需显式加白名单配置。

**上报密钥不回显**：`admin_player_report_key_get/set` 只返回 `********` + 后 4 位和
`key_set`，完整密钥只存在 settings 里（PHP 原样返回完整 key）。

**player_report 限流**：匿名上报按 IP 固定窗口 60 次/分钟，超限 `429`；另有全局 IP 限流。
密钥比较用 `subtle.ConstantTimeCompare`（对齐 PHP `hash_equals`）。

**UC 凭据存储**：PHP 写 `uc_auth.php` 文件；Go 存 settings 的 `uc_auth`（JSON）。
`uc_status` 只回显 `cookie_len`，`uc_cookie_set` 只回显 `verified/nickname`，任何响应都不含
Cookie。`uc_cookie_set` 即使 `verified=false` 也保存 Cookie，这是 PHP 行为，有意保留。

**uc_import**：先 resolve，再逐文件下载（`__puus` 刷新后走 OSS 直链）并上传；
图片最多 15 张、压缩 1600/82，APK 取最大一个解析并上传图标（512/90）。
单个文件失败只进 `errors`，整体仍 `code=0`；`errors` 原样返回。

## 后台用户 / 视频 / 审核域（B13）

收掉最后 11 个 501：

- `admin_users`：page/page_size clamp（1–100）、keyword 同时匹配 username/nickname/email/tags、
  role/is_active 筛选、id ASC；每行附 `lottery_quota/lottery_drawn/lottery_left`
  （复用抽奖域的 `LeftFor`，与 `admin_lottery_quota_*` 口径一致）。
- `admin_user_save`：新建时 username/password 必填；更新时未提交的
  username/nickname/email/bio/role/is_active 沿用旧值。改邮箱会把 `email_verified` 归零；
  头像为空且邮箱是 QQ 邮箱时自动补 qlogo 头像；封禁→启用会推一条「账号已恢复」通知。
  不能改自己的角色，也不能禁用自己。
- `admin_user_delete`：`id<=0` 400、不能删自己、目标不存在 400、最后一个启用管理员 400；
  事务内删 `sessions` + `users`（PHP 两条独立语句）。
- `admin_video_config_get/set`、`admin_video_usage`、`admin_video_clean`：配置读取统一 clamp
  （enabled/auto_clean 0/1、max_mb 1–500、total 100–100000、keep_days 0–3650）；
  占用统计跨 `social_messages` 与 `social_pm_messages`；清理时 video 置空、content 追加
  `[视频已清理]`，并尽力删除本站 S3 对象（失败只记日志，与 PHP `@s3_delete` 一致）。
  手动清理不受 `auto_clean=0` 限制。
- `crash_reports`（最近 100，id DESC）、`harm_reports`（最近 200，status ASC, id DESC）、
  `harm_report_delete` / `harm_report_status`（`id<=0` 400；status 只取 0/1）。

## 迁移

`internal/migrate/migrations/0001_init.up.sql` 合并了 `schema.sql` 与全部
`tools/install_*.php` 的最终结构，共 28 张表；`.down.sql` 逆序删除这 28 张表。

`0003_app_comments.{up,down}.sql` 只新增 `app_comments` 一张表（`CREATE TABLE IF NOT EXISTS`，
可重复执行），不动任何已有对象与数据；down 会删掉该表（含评论数据），只用于回滚。

`0002_align_production.{up,down}.sql` 用于把**已经跑了很多年的旧库**补到 baseline：
up 只做 `CREATE TABLE IF NOT EXISTS` 与 `ALTER .. ADD .. IF NOT EXISTS`，可重复执行；
执行前后各拍一次 `information_schema` 快照，把本次真正新增的对象记进
`_schema_align_journal`。down 按日志逆序撤销，只删 up 亲手加的东西。2026-12-07 实测：
当前生产库已是 baseline 的超集，up 只补 `users.idx_role_active`；13 表的 `schema.sql`
旧库跑完后 baseline 缺失对象为 0，重复执行与 down 还原均通过。

`internal/migrate` 只做**文件加载与语句切分**，没有在启动时连库执行：

- `migrate.Load()` 读取 `0001_init` / `0002_align_production` / `0003_app_comments` 的
  `{up,down}.sql`；
- `migrate.Statements(sql)` 切分语句（处理引号和 `--` 注释）；
- `migrate.SchemaMigrationsDDL` 是版本表 DDL
  （`version/dirty/applied_at`，golang-migrate 风格）。

**本机已在 MariaDB 10.11.14 上执行过**：`0001_init.up.sql` 建出 28 张表，
`migrate.Statements` 的 29 条语句全部成功（28 CREATE + 1 INSERT）。live 测试每次
重置测试库并重跑该 baseline，因此 baseline 的语法和表结构持续受测。

baseline 故意没有包含 `schema.sql` 里的默认管理员 INSERT：那是一条 bcrypt 哈希，
不应随每个新库复制；首个管理员请用受控 SQL 或后台流程创建。

### baseline 与 `schema.sql` 的差异

`schema.sql` 是旧 PHP 安装脚本，baseline 是它的最终态（已并入 `tools/install_*.php`）。
在 MariaDB 10.11 上分别导入后对比 `information_schema`，差异如下：

- **baseline 多 15 张表**：`email_codes`、`captcha_codes`、`notifications`、
  `social_groups`、`social_messages`、`social_group_members`、`social_mutes`、
  `social_reads`、`social_user_mutes`、`social_pms`、`social_pm_messages`、
  `social_pm_reads`、`lottery_prizes`、`lottery_codes`、`lottery_draws`。
- **`users` 多 9 列**：`email`、`email_verified`、`avatar`、`bio`、`tags`、
  `lottery_quota`、`lottery_reset_at`、`lottery_day_reset_at`、`last_login_at`。
  另外 `role` 在 `schema.sql` 是 `NULL DEFAULT 'admin'`，baseline 是
  `NOT NULL DEFAULT 'user'`（新用户不再默认管理员）。
- **`apps` 多 8 列**：`screenshots`、`contributor_qq`、`pack_id`、`is_top`、
  `is_featured`、`release_date`、`is_new`、`new_until`。
- **索引**：除上述新表/新列带来的索引外，唯一差异是 `users.username`：
  `schema.sql` 用列级 `UNIQUE`（索引名 `username`），baseline 用 `uk_username`，语义相同。
- **种子数据**：baseline 不含 `zjyzjy` 默认管理员；多出 3 条 settings：
  `user_tag_presets`、`video_config`、`lottery_config`。两边都有 `latest_version`。
- **数据修正语句**：`schema.sql` 末尾有两条 `UPDATE apps`（回填 `release_date`、
  把近 3 天发布的标成新）。baseline 不包含，因为空库没有历史数据可修。

其余同名表（`categories`、`pan_links`、`clicks`、`settings`、`banners`、`crash_reports`、
`harm_reports`、`sessions`、`ws_client_msgs`、`contributors`、`player_cache`）的列定义一致。

## 与 PHP 的刻意偏离（切流量依据）

以下每一处都是 Go 侧有意与 `api.php` 不同。切流量前请逐条确认可以接受。

### 通用 / 框架

- 全局限流是“每 IP 每分钟”，不是 PHP 的按 action 限流；`FENGLING_RATE_LIMIT_PER_MINUTE=0` 可关闭。
- panic 返回 `HTTP 500 + code 500`；PHP 致命错误的 `code -1` 没有复刻。
- 图形验证码是 Go 绘制的 280×100 PNG（内置点阵字体），token/180 秒/一次性行为一致，
  字形与 PHP 不同；独立入口 `captcha.php` 的大图没有迁移。
- 所有物理删除的 `id<=0` 一律 400（PHP 对部分删除没有该守卫）。
- OpenAPI 生成表里若干写 action 的 `ActionSpec.Admin` 原为 false，已改为 true；
  `openapi/` 契约文件本身未改。
- 内存 store 仅用于测试/联调，不能用于生产。

### 认证 / 账号

- 新增 `reset_password`：PHP 原本只有 `send_code?purpose=reset` 发送验证码、没有任何 action
  消费它（找回密码链路断裂）。Go 与 PHP 现在都实现了这个 action；两侧都把“标记验证码已用 +
  改密码 + 清 `users.token` + 删 sessions”放进同一事务，失败回滚后验证码仍可重试。
- `send_code` 的 SMTP 失败文案与 PHP 一致，但 465 隐式 TLS 分支未经真实 SMTP 联调。
- `admin_user_save` 新建用户时 `username` 必须非空且合法（PHP 只在非空时校验，空用户名能入库）。
- `admin_user_delete` 在事务里删 `sessions` + `users`（PHP 两条独立语句，可能只删一半）。
- `admin_user_delete` 的“至少保留一个管理员”按 `role='admin' AND is_active=1` 计数，与 PHP 相同，
  但删除动作本身是事务的。

### 内容 / 基础写

- `category_delete`：子分类提升为顶级后，把 `apps.category_id` 置 NULL（PHP 留下指向已删分类的孤儿）。
- `app_delete`：事务内删该 app 的 `clicks` 和 `pan_links`，子软件 `pack_id` 置 NULL、
  `banners.app_id` 置 NULL（PHP 只删 app + pan_links）。
- `link_delete`：先删该链接的 `clicks`（PHP 留下孤儿点击）。
- `contributor_delete`：先把 `apps.contributor_qq` 为该 QQ 的清空，再删 contributor（PHP 留下孤儿引用）。
- `category_create/update` 的 name、`contributors.qq` 的唯一冲突返回明确 400，而不是让 DB 抛 500。
- `screenshots` 校验为 JSON 字符串数组（最多 20 条、单条 ≤500 字）并规范化后入库（PHP 原样入库）。
- `app_create/update` 校验 `category_id`/`pack_id` 存在；`release_date` 校验 YYYY-MM-DD。
- `link_create/update` 校验 app 存在、URL 为 http(s)、`pan_type` 白名单；
  `banner_create/update` 校验 app 存在与非空 URL。
- `app_update` 的 `category_id=0`/`pack_id=0` 写 NULL（PHP 写 0）。
- `version_update` 未实现 PHP 的 S3 HEAD 自动计算 `size_mb`，未填按 0。
- `pan_links (app_id, pan_type)` 在 schema/PHP 中本来就没有唯一约束，Go 保持允许重复。
- `harm_report_delete` / `harm_report_status` 增加 `id<=0` 400 守卫（PHP 直接执行 SQL）。
- `crash_reports` / `harm_reports` 的输出字段显式转成 int64/string（PHP 是未转类型的原始行）。

### 后台用户 / 视频

- `admin_video_config_get/usage` 的 `server_upload_max_mb` 恒为 0：PHP 从 `php.ini` 的
  `upload_max_filesize`/`post_max_size` 推算，Go 没有这两个限制。0 表示“不限/无法识别”。
- 视频清理的行顺序是跨两张表的全局 `created_at ASC`（PHP 先拼 `social_messages` 再拼
  `social_pm_messages`，可能先删较新的群视频）。最终删到容量以下的结果一致。
- 视频清理删除 S3 对象失败只记日志、仍清空 DB 字段并计入 `freed_bytes`（与 PHP 的
  `@s3_delete` 行为一致，但 Go 会写一条 warn 日志）。

### 抽奖

- `admin_lottery_codes_delete` 必须显式传 `all/used/unused`，缺参/非法值 400
  （契约 enum 只有 `unused/all` 且默认 `unused`，PHP 的 bug 已修正）。
- `admin_lottery_activity_reset` 与 `admin_lottery_quota_reset_all` 增加契约没有的
  `confirm=1` 守卫；缺参返回 400 且不改数据。
- `lottery_draw` 额外锁 `settings.lottery_config` 行来串行化全站每日上限，比 PHP 的先查后写更严格；
  吞吐略低，但不会超发。已在 MariaDB 10.11 上用 20 并发抢 5 个码验证：恰好 5 次成功，码不重复。

### 社交 / 私聊

- `social_group.message_count` 在单群详情里返回未撤回消息数；PHP 该字段实际输出 0。
- `client_msg_id` 幂等（群聊 + 私聊）用基线已有的 `ws_client_msgs` 表，不是
  `social_messages.client_msg_id`；跨 PHP/Go 路径的幂等不互通。
- 群消息通知只发群成员，与合并后的 `api.php` P0 补丁一致（@所有人/@单人/普通新消息/群公告四处）。
- WebP/GIF 不做重编码：标准库与 `golang.org/x/image` 只有 WebP 解码没有编码，GIF 重编码会丢动画；
  这两种格式保留原图（已通过魔数与尺寸校验）。
- `social_video_upload` 的 `cleaned` 固定 0：PHP 的上传后自动清理依赖服务器磁盘/视频表扫描，
  Go 侧尚未迁移该自动清理任务（手动 `admin_video_clean` 已实现）。

### 播放器

- `player_query` 上游请求改为 IP 级 SSRF 防护（PHP 用 `file_get_contents` 可打任意地址）：
  只允许 http(s)，dialer 在连接前拒绝回环/私网/链路本地/CGNAT/组播；重定向 5 次、超时 6 秒、
  响应体上限 1MB；保存上游 URL 时也做同一套校验。
- 上报密钥接口只回显掩码（`********` + 后 4 位）和 `key_set`，不返回完整 key（PHP 返回完整 key）。
- `player_report` 增加每 IP 60 次/分钟限流（PHP 无）。

### UC 网盘

- 凭据从 `uc_auth.php` 文件改存 settings 的 `uc_auth`（JSON）；登录态与 `cookie_len` 不变。
- `uc_import` 的 APK 解析移植了二进制 `AndroidManifest.xml` 解析与按文件名挑图标，
  **未移植 `resources.arsc` 反查和自适应图标合成**：资源名被混淆或只有分层图标的 APK
  会返回空 `icon_url` 并写入 `errors`。
- `uc_import` 的下载在内存中完成，单文件上限 320MB（PHP 流式写临时文件）。
- `uc_*` 生成表里 `ActionSpec.Admin` 原为 false，已改为 true（OpenAPI 生成遗漏）。

## 仍未覆盖 / 未验证

- **SSE 已移除**：`stream` 返回 410 + WS 地址，不再实现 `sse_run()`。
- 真库验证只跑了 MariaDB 10.11（本机），未跑 MySQL 8；SQL 未使用两者语法不同的特性，
  但 MySQL 8 的默认 `sql_mode`/排序规则仍建议在目标机再跑一次 live 测试。
- 对象存储只用 fake S3 测试，未连真实 S3/R2（SigV4 由 AWS 官方向量保证）。
- SMTP 的 465 隐式 TLS 分支未经真实服务器联调。
- `uc_import` 的 APK 图标在资源名混淆/自适应图标包上会缺失（已通过 `errors` 明示）。
- 内存 store 仅用于测试/联调。
