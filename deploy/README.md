# 部署备忘 (9845)

## Go API 上线（2026-12）

按 action 灰度切换到 Go 的完整方案在 **[RUNBOOK-go-cutover.md](RUNBOOK-go-cutover.md)**：

- `fengling-api.service` / `fengling-api.env.example`：systemd unit 与环境变量模板（127.0.0.1:9102）。
- `nginx-go-api.conf`：把 Go 挂在 `/go-api/`，并附 App 按 action 分流的 `map` 可选段。
- `smoke-go.sh`：只读冒烟（健康检查、列表/详情、401、可选登录/分页、PHP 对比）。
- `schema-precheck.sql`：生产只读预检（28 表、历史缺失列、`users.role`、行数）。
- 迁移在 `go/internal/migrate/migrations/0002_align_production.{up,down}.sql`。

**2026-12-07 实测**：生产库已是 baseline 的超集（28/28 表，0 缺失列，多
`sessions.last_seen_at`），`0002` 在生产只加 `users.idx_role_active`。B4a 说的
“缺 15 表/17 列”是 `schema.sql`（13 表）与 baseline 的差，不是当前生产。

当前线上: `43.248.184.131:9845` (Ubuntu 22.04 / nginx / PHP-FPM 8.1 / MariaDB 10.6)。

## 与旧站的区别

- 旧站 `/api.php`、`/ws` 先交给 `goapi` (127.0.0.1:9100)，源码已丢，不再使用。
- 新站 `/api.php` 与 `*.php` 直接交给 PHP-FPM；`/ws` 反代 `fengling-ws` (127.0.0.1:9101)。
- 客户端仍用 `action=captcha` 之外的 `captcha.php`（大图 560x200），token 同表校验。

## 站点

- 根目录 `/data/www/flfxk`，属主 `www-data`。
- nginx 站点: `deploy/nginx-flfxk.conf` → `/etc/nginx/sites-available/flfxk`。
  - `client_max_body_size 150m`；`fastcgi_param HTTP_AUTHORIZATION` 必须保留，否则 Bearer 认证失效。
- PHP 上传上限: 仓库根 `.user.ini`（128M/140M），站点级生效。
- `config.php` 不入库，由 `config.example.php` 生成（模板里已含 `db()/param()/json_out()` 等引导函数）。

## 数据库

```bash
mysql -uroot -e "CREATE DATABASE flfxk CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
mysql -uroot flfxk < schema.sql
cd /data/www/flfxk && for f in tools/install_*.php; do php "$f"; done
```

`schema.sql` 已补 `sessions` / `ws_client_msgs` / `contributors` / `player_cache` 四张运行时表；
`tools/install_*.php` 负责社交/私聊/视频/抽奖/标签等增量表与列（幂等，可重跑）。

## fengling-ws

```bash
go build -trimpath -ldflags "-s -w" -o fengling-ws .   # 本机交叉编译加 GOOS=linux GOARCH=amd64
install -m 755 fengling-ws /opt/fengling/fengling-ws
install -m 644 deploy/fengling-ws.service /etc/systemd/system/
install -m 600 deploy/ws.env.example /etc/fengling/ws.env   # 填 DSN / API_BASE
systemctl daemon-reload && systemctl enable --now fengling-ws
```

## 验收

```bash
curl -H 'Accept-Language: zh-CN' 'http://HOST:9845/api.php?action=categories'
curl -o /dev/null -w '%{http_code} %{content_type}\n' http://HOST:9845/captcha.php
curl http://127.0.0.1:9101/healthz
nginx -t && systemctl is-active nginx php8.1-fpm mariadb fengling-ws
```

`/ws` 需要有效 token（sessions 表或 users.token），否则返回 401 而不是 101。
