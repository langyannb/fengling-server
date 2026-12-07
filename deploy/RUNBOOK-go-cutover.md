# Go API 上线 Runbook（按 action 灰度）

本文是给操作者执行的方案。仓库里的脚本/配置**没有**在 43.248.184.131 上运行过；
2026-12-07 只做了只读核对（SSH `uname`、`SHOW CREATE TABLE`、`information_schema`）。

环境事实（已核对）：

| 项 | 值 |
|---|---|
| 目标机 | `43.248.184.131`，Ubuntu 22.04.5，kernel 5.15，**x86_64** |
| nginx | 监听 `9845`，站点 `/data/www/flfxk`，`/api.php` → PHP-FPM 8.1 |
| MariaDB | `10.6.23`，库 `flfxk`，现有 **28 张表** |
| 已在跑 | `nginx`、`php8.1-fpm`、`mariadb`、`fengling-ws`（127.0.0.1:9101） |
| 空闲端口 | `9102`（建议），旧 goapi 的 9100 已无进程 |

---

## 0. 结论先行

1. **“生产库缺 15 张表/17 列”已经不成立。** 那是 B4a 拿 `schema.sql`（13 表）和
   `0001_init.up.sql`（28 表）比出来的结果。当前生产库 28 张表齐全，`users` 的 9 列、
   `apps` 的增量列也都在。真正的差异见 §2。
2. 因此 **schema 不是上线的阻塞项**。`0002_align_production` 在生产上只新增
   `users.idx_role_active` 一个索引，其余全是 no-op。
3. Go 产物是静态二进制（`CGO_ENABLED=0`，amd64 10,215,584 B）。
4. 灰度只在 **Vue 后台**逐 action 生效；Flutter 客户端仍打 `/api.php` → PHP。
   如果要让 App 也按 action 走 Go，用 §6.3 的 nginx `map` 方案。

---

## 1. 目标架构

```
浏览器 /(Vue admin) ──> nginx:9845 ──> /data/www/flfxk (index.html + /assets)
                                      └─> /api.php        → PHP-FPM 8.1
                                      └─> /go-api/*       → 127.0.0.1:9102 (Go)
Flutter app ──────────> nginx:9845 ──> /api.php → PHP-FPM（灰度表为空时不变）
fengling-ws:9101 ─────> /internal/publish（Go 写群/私聊后通知，见 §9 风险）
```

Go 的 `httpapi.Server` 只看 **`?action=` 查询参数**，和 `api.php` 完全一致；路径本身
不参与路由（`/`、`/go-api/` 都一样），另有精确的 `/healthz`。所以 nginx 不需要改写
query，只需要把 `/go-api/` 前缀去掉。

---

## 2. 生产库结构 diff（真实结果）

只读导出方式：

```bash
# 结构
ssh root@43.248.184.131 "mysqldump -uflfxk -p'***' --no-data --skip-comments \
  --skip-lock-tables --single-transaction --skip-add-drop-table --no-tablespaces --triggers flfxk" \
  > prod-structure.sql
# 行数
ssh root@43.248.184.131 "mysql -uflfxk -p'***' -N -B -e \
  'SELECT table_name,table_rows FROM information_schema.tables WHERE table_schema=\"flfxk\"'"
```

### 2.1 表

- baseline 28 张，生产 28 张，**缺失 0**，多出 0。
- 无视图、无存储过程、无触发器。

### 2.2 列（按 `information_schema.columns` 比对）

- baseline 236 列，生产 **237** 列。
- **缺失 0**；生产多 1 列：`sessions.last_seen_at`
  （`timestamp NULL DEFAULT current_timestamp() ON UPDATE current_timestamp()`，
  由 ws/历史安装脚本加的，Go 不读它，保留）。
- 21 处定义差异，全部属于“生产更松/注释不同/列顺序不同”，没有 Go 会踩的类型不兼容：

| 类别 | 例子 | 影响 |
|---|---|---|
| 注释缺失 | `apps.screenshots`、`apps.new_until`、`apps.pack_id` | 无 |
| 生产更宽松 | `contributors.{name,bio,sort_order}` 可 NULL；`ws_client_msgs.created_at` NOT NULL | 无（Go 插入都带列） |
| 默认值 | `contributors.qq` 生产无 DEFAULT（Go 总是显式写 qq） | 无 |
| 类型 | `settings.id` 生产 `int unsigned`，baseline `int` | 无 |
| 索引键名 | `sessions.token` 是 UNIQUE（baseline 是 `idx_token` 非唯一） | 生产更强 |

### 2.3 索引

- 生产缺 `users.idx_role_active`（Go 的 `WHERE role='admin' AND is_active=1` 会用到）。
- 生产 `contributors.qq` / `sessions.token` 已分别有唯一索引（名字不同），
  所以 0002 **故意不**再补 `uk_qq` / `idx_token`，避免重复索引。
- 生产 `users` 同时有 `username` 和 `uk_username` 两个等价唯一索引（历史遗留，不动）。

### 2.4 结论

生产 = baseline 的超集。`0002` 在生产上唯一会做的事：加 `users.idx_role_active`。
表结构不再需要“大迁移”。

---

## 3. 迁移 `0002_align_production`

文件：

- `go/internal/migrate/migrations/0002_align_production.up.sql`
- `go/internal/migrate/migrations/0002_align_production.down.sql`

设计：

- up 只包含 `CREATE TABLE IF NOT EXISTS` 和
  `ALTER TABLE .. ADD COLUMN/KEY IF NOT EXISTS`，**不删、不改、不写业务行**，可重复执行。
- 执行前/后各拍一次 `information_schema` 快照（`_schema_align_0002_before/after`），
  把本次真正新增的对象写进 `_schema_align_journal`。
- down 读 journal，按逆序执行记录的 `undo`，**只删 up 亲手加的对象**。
  在生产上 journal 只有 `users.idx_role_active`，down 就只删这个索引。
- 文件名是 MariaDB 语法（`ADD .. IF NOT EXISTS`）。**不要**在 MySQL 8 上跑。

### 3.1 迁移测试（本机 MariaDB 10.11，非生产）

| 场景 | 结果 |
|---|---|
| fresh：只跑 0001 → 0002 | journal 0 条，no-op |
| `schema.sql` 旧库（13 表）→ 0002 | 补 15 表 + 9 列 + 3 索引；baseline 缺失对象 **0**；行数不变（users/settings）；重复执行 journal 不变；down 后结构与迁移前**逐字节一致**（fingerprint diff 为空） |
| 生产结构 + 生产数据副本（30,417 行）→ 0002 | 只加 `users.idx_role_active`；28 表行数逐表不变 |
| Go live 测试：`0001+0002` 经 `migrate.Statements` 在 MariaDB 建库 | `internal/store`、`internal/httpapi`（140 action）全部通过 |
| 生产结构副本 → 0003（本机） | 只新增 `app_comments`；其余表结构/索引不变，users/apps/categories 行数与校验和不变；重复执行无变化；down 恢复原结构 |

复现命令（本机）：

```bash
# 迁移结构测试
mariadb --socket=/tmp/opencode/deploy-runbook-work/mysqld.sock -uroot flfxk \
  < go/internal/migrate/migrations/0002_align_production.up.sql
mariadb ... flfxk < go/internal/migrate/migrations/0002_align_production.down.sql

# Go 真库测试
mkdir -p /tmp/opencode/mysql-data
mariadb-install-db --user=root --datadir=/tmp/opencode/mysql-data \
  --auth-root-authentication-method=normal --skip-test-db
mariadbd --user=root --datadir=/tmp/opencode/mysql-data \
  --socket=/tmp/opencode/mysql.sock --port=3307 --bind-address=127.0.0.1 &
mariadb --socket=/tmp/opencode/mysql.sock -uroot \
  -e "CREATE DATABASE fengling_test CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
cd fengling-server/go
FENGLING_TEST_DSN='root:@tcp(127.0.0.1:3307)/fengling_test?charset=utf8mb4&loc=Local' \
  go test ./internal/store/ ./internal/httpapi/ ./internal/migrate/ -count=1
```

### 3.2 生产上怎么跑（操作者执行，先备份）

```bash
ssh root@43.248.184.131
mysqldump -uflfxk -p'***' --single-transaction --routines --triggers flfxk \
  | gzip > /root/flfxk-before-0002-$(date +%Y%m%d%H%M).sql.gz

# 先只读预检
mysql -uflfxk -p'***' flfxk < deploy/schema-precheck.sql

# 迁移（唯一会写结构的步骤）
mysql -uflfxk -p'***' flfxk < go/internal/migrate/migrations/0002_align_production.up.sql

# 核对：应只有 users.idx_role_active
mysql -uflfxk -p'***' -e "SELECT kind,object_name FROM flfxk._schema_align_journal"
```

如果预检显示 15 张表缺失（说明这是旧库），备份更重要，并先确认 `users.role` 的默认值
（见 §3.4）。

### 3.3 锁表评估

生产实际只会执行：

```sql
ALTER TABLE users ADD KEY IF NOT EXISTS idx_role_active (role, is_active);
```

`users` 只有 60 行，InnoDB 加索引是秒级、短暂 metadata lock；**不需要**
`pt-online-schema-change`。

最坏情况（旧库第一次跑 0002）：

- 15 个 `CREATE TABLE`：空表，瞬时。
- `users` 加 9 列（表 60 行）、`apps` 加 3 列（88 行）：MariaDB 10.3+ 的
  instant ADD COLUMN（无 `AFTER`）基本瞬时。
- 新建表的索引随建表完成。
- 仍是秒级。若未来把该脚本用到百万行级表，再加 `pt-online-schema-change`；
  现在没有这个必要。建议仍在业务低峰执行，并先 `SHOW PROCESSLIST` 确认无长事务。

### 3.4 旧库遗留的 `users.role`（不在 0002 里自动改）

`schema.sql` 时代的定义是 `role VARCHAR(20) DEFAULT 'admin'` 且可 NULL；baseline 是
`NOT NULL DEFAULT 'user'`。生产现在已经是后者。旧库如预检输出不是 `NO / user`，手工执行：

```sql
SELECT COUNT(*) FROM users WHERE role IS NULL;   -- 必须为 0
ALTER TABLE users MODIFY role VARCHAR(20) NOT NULL DEFAULT 'user' COMMENT '角色 user/admin';
```

这条会改列定义但不动已有值；不要放进 0002，因为它无法被 journal 精确回滚。

---

## 4. 构建

已验证（本机 Go 1.27.4；`go.mod` 要求 1.24+）：

```bash
cd fengling-server/go
go build ./...
go test ./...        # 无 DSN 时 live 测试 skip
```

目标机是 **x86_64**，交叉编译：

```bash
cd fengling-server/go
VER=$(git describe --tags --always --dirty)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
  -ldflags "-s -w -X main.version=$VER" -o fengling-api ./cmd/server
```

产物（2026-12-07 实测）：

| 架构 | 大小 | 动态依赖 |
|---|---|---|
| linux/amd64 | 10,215,584 B（9.7 MiB） | 无（`ldd` = not a dynamic executable） |
| linux/arm64 | 9,437,344 B（9.0 MiB） | 无 |

`CGO_ENABLED=0` 可以且应该关：依赖只有 `go-sql-driver/mysql`、`x/crypto`、`x/image`，
都是纯 Go；MySQL 驱动走纯 Go 协议。`go version -m` 里已记录 `CGO_ENABLED=0`。
版本号会出现在 `GET /healthz`：`{"ok":true,"version":"a8c5813"}`。

---

## 5. 安装服务（操作者执行）

```bash
install -d -o root -g root -m 755 /opt/fengling
install -m 755 fengling-api /opt/fengling/fengling-api
install -m 644 deploy/fengling-api.service /etc/systemd/system/fengling-api.service
install -d -o root -g root -m 750 /etc/fengling
install -m 600 deploy/fengling-api.env.example /etc/fengling/api.env
vi /etc/fengling/api.env        # 填 DSN / S3 / SMTP（从 config.php 抄，勿入库）
systemctl daemon-reload
systemctl enable --now fengling-api
systemctl status fengling-api --no-pager
curl -s http://127.0.0.1:9102/healthz
journalctl -u fengling-api -n 50 --no-pager
```

unit 要点：`User=www-data`、`Restart=always`、`RestartSec=2`、JSON 日志进 journal、
`ProtectSystem=strict`（进程不写本地盘，上传直传 S3）、`LimitNOFILE=65535`。

环境变量（`/etc/fengling/api.env`）：

- `FENGLING_ADDR=127.0.0.1:9102`
- `FENGLING_STORE=mysql`
- `FENGLING_DB_DSN=flfxk:***@tcp(127.0.0.1:3306)/flfxk?charset=utf8mb4&loc=Local`
  **不要加 `parseTime=true`**（会改变 DATETIME 输出）；不要设 `time_zone`——
  PHP 和 Go 都继承 MariaDB 的 `+08:00` 会话时区，保持一致。
- `FENGLING_S3_*` / `FENGLING_SMTP_*`：从 `config.php` 抄；SMTP 端口 465。
- `FENGLING_WS_NOTIFY_URL/TOKEN`：当前 `ws.env` 没有 token，保持两空
  （只会在启动时 warning，HTTP 写入暂不实时推送，和现在 PHP 的行为一致）。

---

## 6. nginx 与 Vue 灰度

### 6.1 nginx

把 `deploy/nginx-go-api.conf` 里的 `location ^~ /go-api/ { ... }` 放进
`/etc/nginx/sites-available/flfxk` 的 `server { listen 9845; ... }` 内：

```bash
nginx -t && systemctl reload nginx
curl -s http://127.0.0.1:9102/healthz              # 直连
curl -s 'http://127.0.0.1:9845/go-api/?action=categories' | head -c 120
```

`proxy_pass` 末尾的 `/` 会把 `/go-api/?action=x` 变成 `/?action=x`；Go 只看 query。
`^~` 防止 `/go-api/foo.php` 落到 PHP 正则 location。

### 6.2 Vue 后台

`admin/src/api.js` 在**构建时**读取：

- `VITE_GO_API_BASE=/go-api/`（必须带末尾斜杠；否则 nginx 的 `/go-api/` 前缀不匹配）
- `VITE_GO_ACTIONS=login,user_me,apps,...`（逗号分隔，空 = 全 PHP）

每次调整 action 名单都要重新构建，不能只改线上文件：

```bash
cd fengling-server/admin
VITE_GO_API_BASE=/go-api/ VITE_GO_ACTIONS='<本批 action>' npm run build
# 备份后发布；线上后台入口是根路径 /
ssh root@43.248.184.131 "cp -a /data/www/flfxk/index.html /data/www/flfxk/index.html.bak.$(date +%s)"
rsync -a --delete admin/dist/assets/ root@43.248.184.131:/data/www/flfxk/assets/
rsync -a admin/dist/index.html root@43.248.184.131:/data/www/flfxk/index.html
```

当前线上 `index.html`/`assets` 里没有 `go-api` 字样，即现在全部走 PHP，符合预期。

### 6.3 （可选）让 App 也按 action 走 Go

Flutter 客户端不能改构建变量。若要让 App 的流量也逐 action 切，给 `/api.php` 加
`map`（见 `nginx-go-api.conf` 注释），命中名单的请求内部 rewrite 到 `/go-api/`：

```nginx
map $arg_action $go_api_action {
    default 0;
    "~^(categories|apps|app_detail|banners|contributors|version|notice_get|video_config)$" 1;
}
location = /api.php {
    if ($go_api_action) { rewrite ^ /go-api/ last; }
    include snippets/fastcgi-php.conf;
    fastcgi_pass unix:/run/php/php8.1-fpm.sock;
    fastcgi_read_timeout 300s;
    fastcgi_param HTTP_AUTHORIZATION $http_authorization;
}
```

`rewrite` 保留 method/body/query，登录态 token 两边共用同一张 `sessions`/`users` 表。
建议等 §7 的 A/B 两批在后台稳定后再启用。

---

## 7. 切换顺序（按 action 灰度）

名单取自 `go/internal/httpapi/actions.go`（140 个）。每一批先把对应 action 放进
`VITE_GO_ACTIONS`，构建、发布、跑冒烟、观察一个窗口，再进下一批。

### 批次 A：只读（46 个）

公开读 + 后台只读列表；即使有写入也只是验证码/缓存这类一次性行。

```
about_config_get,admin_group_members,admin_groups,admin_lottery_codes,admin_lottery_config_get,admin_lottery_draws,admin_lottery_prizes,admin_lottery_quota_all,admin_lottery_window_preview,admin_notification_list,admin_player_api_get,admin_player_report_key_get,admin_pm_conversations,admin_pm_messages,admin_social_messages,admin_tags,admin_users,admin_video_config_get,admin_video_usage,app_detail,apps,banners,captcha,categories,contributor_apps,contributors,crash_reports,harm_reports,lottery_info,lottery_records,notice_get,notifications,player_query,pm_conversations,pm_messages,social_group,social_group_images,social_group_members,social_groups,social_messages,stats,uc_status,user_me,user_profile,version,video_config
```

前置检查：`/healthz` 200；`schema-precheck.sql` 缺失项为空；Go 日志无启动 warning
（S3/SMTP 未配置除外，此时上传/发信类 action 还没切）。
观察：Go JSON 日志里 `action`/`status`/`duration_ms`；nginx 5xx；PHP 访问日志对比；
`deploy/smoke-go.sh`（含 `--compare` 与 PHP 对读）。

### 批次 B：低风险写（23 个）

登录、注册、验证码、上报、自己的消息/已读/撤回、资料、加群/退群。

```
crash_report,email_verify,email_verify_send,harm_report,link_click,login,logout,notification_delete,notification_read,player_report,pm_read,pm_recall,pm_send,register,send_code,social_group_join,social_group_leave,social_mute_set,social_read,social_recall,social_send,user_avatar,user_update
```

前置：备份（写操作开始）；`FENGLING_SMTP_*`/`S3_*` 已配置，否则 `register`/`send_code`/
上传会 500；用专用账号跑一次真登录冒烟（会轮换该账号 `users.token`）。
观察：登录失败率、注册验证码成功率、`social_send`/`pm_send` 的 5xx 与消息落库量；
ws 未配置 token 时 HTTP 写入不会实时推送（与现状一致）。

### 批次 C：内容/后台写（37 个）

CRUD 的“增/改”、配置、标签、禁言、上传、UC。

```
about_config_set,admin_group_save,admin_lottery_config_set,admin_lottery_prize_save,admin_lottery_quota_set,admin_player_api_set,admin_player_cache_set,admin_player_report_key_set,admin_tag_preset_save,admin_user_mute,admin_user_save,admin_user_tags_set,admin_user_unmute,admin_video_config_set,app_create,app_update,banner_create,banner_update,category_create,category_update,contributor_create,contributor_update,harm_report_status,link_create,link_update,notice_set,social_image_upload,social_video_upload,uc_cookie_set,uc_import,uc_logout,uc_qr_create,uc_qr_poll,uc_resolve,upload,upload_apk,version_update
```

前置：S3 桶/公开域名可用（上传）；UC 账号可登录（`uc_*`）；确认没人正在做同名 CRUD。
观察：写入后 PHP 端能读到（同库）；上传 200 且对象可访问；`categories`/`apps` 的
PHP vs Go 读结果一致。

### 批次 D：高危写（30 个）

删除、重置、批量导入、发通知、清空消息、抽奖、改密码、全站禁言/公告、废弃 stream。

```
admin_group_delete,admin_group_member_remove,admin_lottery_activity_reset,admin_lottery_codes_delete,admin_lottery_codes_import,admin_lottery_prize_delete,admin_lottery_quota_reset,admin_lottery_quota_reset_all,admin_notification_delete,admin_notify_send,admin_player_cache_delete,admin_pm_clear,admin_pm_message_delete,admin_social_message_clear,admin_social_message_delete,admin_tag_preset_delete,admin_user_delete,admin_video_clean,app_delete,banner_delete,category_delete,contributor_delete,harm_report_delete,link_delete,lottery_draw,reset_password,social_group_allmute_set,social_group_notice_set,stream,user_password
```

前置：**全库备份**；抽奖先确认 `lottery_config`/库存；删除类先用测试 id；确认
`stream` 已无客户端依赖（Go 返回 410）。
观察：删除/重置后行数与预期一致；`lottery_draw` 并发（事务/唯一 code）；密码修改后用
旧 token 复验；错误率阈值建议 >0.5% 或任一 5xx 立即回滚本批。

第一批只切后台；App 仍全 PHP。等 A–D 全绿后，才考虑 §6.3 用 nginx `map` 放 App 流量。

---

## 8. 回滚

按“改了什么就退什么”，从外到内：

### 8.1 Vue（最快，全 PHP）

用空名单重新构建并发布（`VITE_GO_ACTIONS` 为空）：

```bash
cd fengling-server/admin
VITE_GO_API_BASE= VITE_GO_ACTIONS= npm run build
rsync -a --delete admin/dist/assets/ root@43.248.184.131:/data/www/flfxk/assets/
scp admin/dist/index.html root@43.248.184.131:/data/www/flfxk/index.html
```

或者先把上一版 `index.html` + `assets` 的备份还原。清空后 `api.js` 的 `baseFor()`
对每个 action 都返回 PHP。

### 8.2 nginx（让 Go 不可达）

- 只回滚 App 的按 action 分流：删掉 `map` + `if ($go_api_action)`，`nginx -t && reload`。
- 完全摘掉 Go：删掉 `location ^~ /go-api/`，`nginx -t && systemctl reload nginx`。
- `/api.php` 始终指向 PHP-FPM，回滚期间不需要动 PHP。

### 8.3 服务

```bash
systemctl disable --now fengling-api
# 确认 9102 不再监听
ss -ltnp | grep 9102
```

### 8.4 数据库

`0002` 在生产上只加了 `users.idx_role_active`。需要退：

```bash
mysql -uflfxk -p'***' -e "SELECT kind,object_name FROM flfxk._schema_align_journal"
mysql -uflfxk -p'***' flfxk < go/internal/migrate/migrations/0002_align_production.down.sql
```

down 只删 journal 里记录的对象；如果 journal 为空（说明 up 没加任何东西），down 是
no-op，不会误删现有表。**注意**：不要把 down 交给 `migrate.Statements()` 切分，
它包含 `DELIMITER` 与存储过程，必须用 `mysql < file` 执行。

数据本身没有“回滚”：Go 和 PHP 写同一个库，Go 写坏的数据要靠备份/人工修复。
所以批次 B/C/D 前必须备份；D 批的删除类先小范围验证。

### 8.5 回滚顺序建议

1. 先回滚 Vue（用户立刻回到 PHP）。
2. 观察 5 分钟，确认 PHP 正常。
3. 再决定是否摘 nginx / 停服务。
4. 迁移 down 只在确认 journal 有内容且需要退结构时做。

---

## 9. 冒烟脚本

`deploy/smoke-go.sh`，不写业务数据；只有设置了 `SMOKE_USER/SMOKE_PASS` 才会真登录
（会轮换该账号 token，请用专用账号）。

```bash
# 直连 Go
SMOKE_BASE=http://127.0.0.1:9102 ./deploy/smoke-go.sh

# 走 nginx
SMOKE_BASE=http://43.248.184.131:9845/go-api ./deploy/smoke-go.sh

# 和 PHP 逐 JSON 对比只读 action
SMOKE_BASE=http://43.248.184.131:9845/go-api \
SMOKE_PHP_BASE=http://43.248.184.131:9845/api.php \
./deploy/smoke-go.sh --compare

# 带登录 + 分页
SMOKE_BASE=... SMOKE_USER=smoke SMOKE_PASS='***' ./deploy/smoke-go.sh
```

覆盖：`/healthz`（200 + 版本号）、`categories`/`banners`/`version`/`contributors`/
`notice_get`/`video_config`、`apps` 列表 + `app_detail` 详情、`contributors` 不泄露 qq、
无 token `user_me` → 401、错误密码不返回 token；有凭据时再加登录、`user_me`、
`admin_users` 分页（非管理员 403 时跳过并提示）。

---

## 10. 上线风险清单

1. **schema 前提已过时**：不要再按“缺 15 张表”做迁移计划；以 §2 的实测为准。
2. **只有后台可逐 action**：Flutter 仍全 PHP；要让 App 切换必须加 nginx `map`
   （§6.3），或发版改客户端。
3. **登录会轮换 `users.token`**：Go 的 login 和 PHP 一样更新 `users.token` 并插
   `sessions`。冒烟/测试请用专用账号，别拿真实管理员反复登录。
4. **ws 实时推送未接通**：`ws.env` 没有 `FENGLING_WS_NOTIFY_TOKEN`，无论 PHP 还是 Go，
   HTTP 写入的消息都不会 `POST /internal/publish`。要开实时，需同时给 ws 和 api.env
   配 token；否则 `social_send`/`pm_send` 只落库。
5. **全局限流**：Go 是每 IP 每分钟 240 次（`FENGLING_RATE_LIMIT_PER_MINUTE`），
   PHP 可能按 action 限流。后台多人共用出口 IP 或批量导入时可能 429，必要时调大。
6. **上传/邮件依赖外部配置**：S3/SMTP 没配好时对应 action 会 500，不要放进 A 批。
7. **时区**：不要在 DSN 里加 `time_zone`；生产 MariaDB 会话是 `+08:00`，PHP 也用它。
   加了反而会让 Go 和 PHP 写出不同时间。
8. **迁移是 MariaDB 10.6 专用语法**：别在 MySQL 5.7/8 上执行。
9. **`_schema_align_journal` 会常驻**：空表，用于 down；不影响业务，别手工删。
10. **未执行任何部署**：本仓库只提供脚本/配置；所有 SSH 命令需操作者在维护窗口执行，
    并先备份。
