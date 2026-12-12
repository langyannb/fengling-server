# 风铃管理后台

Vue 3 + TypeScript + Vite + Naive UI 的管理后台（由 soybean-admin 裁剪），对接 `server/` 的 Laravel API。

## 目录结构

```
src/
├── views/
│   ├── _builtin/            登录、403、404
│   └── manage/
│       ├── apps/            软件列表 + 编辑（含上传、推荐/新品/投稿人）
│       ├── categories/      分类管理
│       ├── banners/         轮播图
│       ├── version/         版本发布
│       ├── notice/          公告设置
│       ├── about/           关于 / 联系方式
│       ├── contributors/    投稿人
│       ├── users/           用户管理
│       ├── groups/          群组管理
│       ├── messages/        群消息
│       ├── pms/             私聊管理
│       ├── notifications/   通知下发
│       ├── lottery/         抽奖（奖品 / 卡密 / 中奖）
│       ├── crash-reports/   崩溃日志
│       ├── harm-reports/    和谐反馈
│       ├── uc/              UC 网盘（只读状态）
│       └── video/           视频消息
├── service/api/             每个域一个文件：apps / content / people / social / misc
├── service/request/         axios 封装（token、统一响应、401 退登）
├── typings/api/             全局 Api 命名空间的接口类型
├── router/routes/index.ts   菜单与路由（自定义，覆盖 elegant 生成结果）
└── locales/langs/           zh-cn / en-us 文案（route.* 同时是菜单标题）
```

## 页面清单

| 菜单 | 路由 | 说明 |
|---|---|---|
| 软件管理 | `/manage/apps` | 列表、搜索、分类筛选、编辑（图标/截图/推荐/新品/投稿人/网盘链接） |
| 分类管理 | `/manage/categories` | 两级父级、图标、排序、删除保护（启用开关已移除，公开接口不读） |
| 轮播图 | `/manage/banners` | 图片上传、排序、链接、启停 |
| 版本发布 | `/manage/version` | `settings.latest_version`、APK 上传、强制更新 |
| 公告设置 | `/manage/notice` | 纯文本，客户端在关于页底部展示 |
| 关于 / 联系 | `/manage/about` | QQ 群/频道/捐赠 + 关于页标题/副标题 |
| 投稿人 | `/manage/contributors` | QQ 头像、贡献数、增删改 |
| 用户管理 | `/manage/users` | 搜索、角色/状态筛选、改昵称/简介/标签/角色/启用 |
| 群组管理 | `/manage/groups` | 成员数、群资料、全体禁言、解散 |
| 群消息 | `/manage/messages` | 群筛选、搜索、只读、删单条 |
| 私聊管理 | `/manage/pms` | 会话列表 + 只读聊天记录 |
| 通知下发 | `/manage/notifications` | 单发 / 全员、跳转链接（msg/pm/notice/http）、删除 |
| 抽奖管理 | `/manage/lottery` | 活动配置、奖品、卡密批量导入、中奖记录 |
| 崩溃日志 | `/manage/crash-reports` | 设备/版本筛选、堆栈详情 |
| 和谐反馈 | `/manage/harm-reports` | 筛选、状态更新、详情 |
| UC 网盘 | `/manage/uc` | 扫码登录、分享解析、导入软件（写 apps + pan_links） |
| 视频消息 | `/manage/video` | 视频开关/上限配置、群/私聊视频、打开、删除 |
| 系统设置 | `/manage/settings` | 站点/注册/邮件/安全/上传/功能/链接 7 组，含测试邮件 |
| 评论管理 | `/manage/comments` | 按软件/关键字筛选、纯文本展示、删除（软删） |

## API 约定

- 统一响应：`{ code: number, msg: string, data: T }`，`code === 0` 为成功。
- 认证：`Authorization: Bearer <users.token>`，`admin.token` 中间件校验 `role=admin`；登录复用已有 token，多端不互踢。
- 列表：`?page=&pageSize=&keyword=`，`pageSize` 上限 100，返回 `{ items, total, page, pageSize }`。
- 上传：`POST /api/admin/upload`（`file`，图片或 apk/zip），返回 `{ url }`。
- 错误：`code` 非 0 且 `msg` 可直接展示；401 触发前端退出登录。

### 端点一览

```
POST /api/admin/login                    GET  /api/admin/me
GET  /api/admin/apps                     GET/PUT /api/admin/apps/{id}
GET  /api/admin/category-options         POST /api/admin/upload
GET/POST/PUT/DELETE /api/admin/categories[/{id}]
GET/POST/PUT/DELETE /api/admin/banners[/{id}]
GET/PUT /api/admin/version
GET/PUT /api/admin/notice
GET/PUT /api/admin/about
GET/POST/PUT/DELETE /api/admin/contributors[/{id}]
GET/PUT/DELETE /api/admin/users[/{id}]
GET/PUT/DELETE /api/admin/groups[/{id}]
GET/DELETE /api/admin/group-messages[/{id}]
GET /api/admin/pms                      GET /api/admin/pms/{id}/messages
GET/POST/DELETE /api/admin/notifications[/{id}]
GET/PUT /api/admin/lottery/config
GET /api/admin/lottery/prizes|codes|draws
POST /api/admin/lottery/codes/import     DELETE /api/admin/lottery/codes/{id}
GET /api/admin/crash-reports[/{id}]
GET/PUT /api/admin/harm-reports[/{id}]
GET /api/admin/uc/status
POST /api/admin/uc/qr | qr/poll | resolve | import | logout
GET/PUT /api/admin/video-config
GET/PUT /api/admin/settings    POST /api/admin/settings/test-mail
GET /config.json                                客户端公开配置（60s 缓存）
GET/DELETE /api/admin/video-messages[/{source}/{id}]
```

## 移动端表单规范（< 768px）

- 宽度：`isMobile ? '100vw' : 420/440/460`，窄屏铺满视口。
- 内容内边距 16px，footer 带 `env(safe-area-inset-bottom)`。
- 栅格 `:cols="isMobile ? 1 : 2"`，禁止写死两列。
- 列表用双渲染：`<div class="... md:hidden">` 卡片 + `<div class="hidden md:block">` 表格，避免 JS 断点首帧错位。
- 表单 `label-placement="top"`，输入框 `w-full`。

## 新增一个页面

1. `src/typings/api/<domain>.d.ts`：声明 `Api.<Domain>` 类型。
2. `src/service/api/<domain>.ts`：封装接口，并在 `service/api/index.ts` 导出。
3. `src/views/manage/<domain>/index.vue`：列表（搜索/筛选/分页 + 卡片/表格双渲染）；表单放 `modules/`（抽屉或弹窗）。
4. `src/router/routes/index.ts` 的 `appRoutes` 增加路由，`meta.i18nKey` 指向 `route.<name>`。
5. `src/locales/langs/{zh-cn,en-us}.json` 增加 `route.<name>`。
6. 不在 `elegant/` 下手改：views 目录变化后插件自动生成 `imports.ts`，自定义路由优先。

## settings 分组

键格式 `group.field`，读写同一张 `settings` 表；`App\Support\Settings` 负责默认值/类型/60s 缓存。

| 组 | 字段 |
|---|---|
| `site` | site_name, site_logo, site_url, icp, footer_text, contact_email, min_app_version, maintenance_message |
| `register` | enabled, require_email, require_captcha, username_min, username_max, password_min |
| `mail` | enabled, host, port, secure, username, password(加密), from_address, from_name |
| `security` | captcha_enabled, login_max_attempts, login_lock_seconds, send_code_interval, send_code_daily, send_code_ip_hourly |
| `upload` | image_max_mb, image_max_width, image_quality, apk_max_mb, video_max_mb, video_total_mb, video_keep_days |
| `feature` | video_enabled, comments_enabled, comments_need_review, lottery_enabled, social_enabled, harm_report_enabled |
| `links` | qq_group, qq_channel, qq_url, website, github, feedback, donate, banner_text, banner_sub, app_name, intro |

`mail.password` 用 Laravel `Crypt` 加密存储，接口只返回空串 + `_meta.mail_password_configured`。

## 公开配置 config.json

`GET /config.json`（Laravel，60s 缓存）输出客户端所需且不含敏感信息的字段。旧站根路径的静态副本用：

```bash
sh scripts/publish-config.sh http://43.248.184.131:9851
```

脚本会 curl 线上 `/config.json` 并写到服务器的 `/data/www/flfxk/config.json`（不改 api.php）。

## 冒烟测试

```bash
cd server
sh scripts/smoke-admin.sh                       # 本地
sh scripts/smoke-admin.sh http://43.248.184.131:9851   # 线上
```

逐项请求主要 GET 端点，输出 `code=0` 与条数，任一失败退出码非 0。
