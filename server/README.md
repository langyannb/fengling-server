# 风铃分享库 · 新后端（Laravel 13 + Filament 5）

阶段 0 骨架，只验证「能跑起来、后台能登录」，尚无业务页面。

旧 PHP 后端（`../api.php`、`../admin/`、`../ws/`、`../go/`、`../schema.sql` 等）原样保留在仓库根，灰度期可继续对外服务；本应用独立在 `server/` 子目录，可随时回滚。

## 本地启动

```bash
cd server
composer install
cp .env.example .env
php artisan key:generate
# .env 里填好 DB_PASSWORD（本机开发库 fengling_dev）
php artisan migrate
php artisan filament:assets        # 前端资源（public/css|js|fonts/filament 被 gitignore）
php artisan serve --host=0.0.0.0 --port=8000
```

后台地址：<http://127.0.0.1:8000/admin>（未登录会 302 到 `/admin/login`）。

## 建管理员

命令行交互方式：

```bash
php artisan make:filament-user
```

或一次性脚本：

```bash
php artisan tinker --execute="App\Models\User::create(['name'=>'Admin','email'=>'admin@example.com','password'=>bcrypt('改我')]);"
```

登录后即可看到 `Apps` 资源（对应 `apps` 表，字段对齐旧 `schema.sql` 的子集）。

## 本机开发数据库

MariaDB 10.11（`127.0.0.1:3306`），开发库 `fengling_dev`，本地账号 `fengling`。本机 MariaDB 用 root 手动启动：

```bash
mariadbd --user=root --datadir=/var/lib/mysql --socket=/run/mysqld/mysqld.sock --port=3306 &
```

没有 MySQL 服务端时可临时退回 SQLite：`DB_CONNECTION=sqlite` + `DB_DATABASE=/绝对路径/database.sqlite`，再 `php artisan migrate`（需要 `pdo_sqlite` 扩展）。

## 切生产 MySQL

1. `.env` 改 `APP_ENV=production`、`APP_DEBUG=false`、`APP_URL=https://...`，`DB_*` 指向生产库（只给本应用单独建库，不要复用旧 `api.php` 的库）。
2. `php artisan migrate --force`。
3. `php artisan config:cache && php artisan route:cache && php artisan view:cache`。
4. `php artisan filament:assets`，Web 根指向 `server/public`；旧 `api.php` 继续由原站点根目录提供，两者互不影响。
5. 上线前把 `App\Models\User::canAccessPanel()` 从 `return true` 改成角色判断（现在任何账号都能进后台）。

## 离线部署（推荐）

服务器（43.248.184.131）访问 github.com / codeload 全超时，服务器上跑 `composer install` 会退化到国内镜像并**降级依赖**（曾把 `league/commonmark` 压到 2.10.11，与本地 `composer.lock` 的 2.10.12 不一致），造成版本漂移。因此部署时 **vendor 由本地生成、整包上传，服务器上不再执行任何 composer 命令**。

1. 本地（`composer.lock` 是唯一权威版本）：

   ```bash
   cd server
   composer install --no-dev --optimize-autoloader
   composer show league/commonmark   # 应与 lock 一致（2.10.12）
   ```

2. 整目录同步到服务器，**包含 `vendor/`**：

   ```bash
   rsync -az --no-owner --no-group --delete \
     --exclude '.env' --exclude 'node_modules/' \
     --exclude '/storage/logs/*.log' --exclude '/bootstrap/cache/*' --exclude '/vendor/' \
     ./ root@43.248.184.131:/data/www/fengling-laravel/
   # vendor 单独一段，带 --delete 清掉旧版本残留文件
   rsync -az --no-owner --no-group --delete \
     ./vendor/ root@43.248.184.131:/data/www/fengling-laravel/vendor/
   ssh root@43.248.184.131 'chown -R www-data:www-data /data/www/fengling-laravel'
   ```

3. 容器内重建缓存（容器 WorkDir 是 `/var/www/html`，必须显式指定 `-w`）：

   ```bash
   docker exec -w /data/www/fengling-laravel fengling-laravel-php \
     sh -c 'php artisan optimize:clear && php artisan config:cache && php artisan route:cache && php artisan view:cache'
   ```

4. 验证：`composer show` 的版本、`curl -s -o /dev/null -w '%{http_code}' http://43.248.184.131:9850/admin` 应为 302，登录后 dashboard 200。

**注意**：服务器上不要跑 `composer install` / `composer update`；新增依赖只能在本地装好再同步 `vendor/` 与 `composer.lock`。回滚 = 用上一个提交重新执行第 1~3 步。

## 测试

```bash
php artisan test
```

`tests/Feature/AdminPanelTest.php` 覆盖：游客访问 `/admin` 跳登录页、登录用户能进 dashboard。

## 目录

- `server/` — 本应用
- `../api.php`、`../admin/`、`../ws/`、`../go/`、`../schema.sql` — 旧后端，未改动
