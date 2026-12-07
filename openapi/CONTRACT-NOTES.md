# 风铃分享库 PHP API 契约备注（B1 冻结）

> 依据：`fengling-server/api.php`（140 个 case）、`schema.sql`（243 行）、
> `tools/install_*.php`（增量列/表）、`uc.php`、`apk.php`、`captcha.php`。
> 本文只写从代码能确认的事实；无法确认的字段在 §5 标“未确定”。
> `reset_password` 是后来补上的 action（原链路断裂，见 §6.1），契约与 PHP/Go 实现同步。

## 0. 文件树与 action 覆盖（140/140）

```
fengling-server/openapi/
├── openapi.yaml                          # 汇总（140 个 path $ref + 71 个 schema $ref）
├── CONTRACT-NOTES.md                     # 本文件
├── paths/
│   ├── auth.yaml                         # 14
│   ├── player.yaml                       #  8
│   ├── profile-pm.yaml                   #  6
│   ├── community.yaml                    # 19
│   ├── lottery-notify.yaml               #  6
│   ├── admin-groups-messages.yaml        # 11
│   ├── admin-lottery.yaml                # 15
│   ├── admin-pm-tags.yaml                #  8
│   ├── base.yaml                         # 29
│   ├── content.yaml                      # 17
│   └── uc.yaml                           #  7
└── components/
    ├── envelope.yaml                     # 信封/错误/安全方案/通用响应
    └── schemas/
        ├── user.yaml                     # Tags, User, AdminUser, UserBrief, UserProfile
        ├── content.yaml                  # 分类/软件/链接/轮播/投稿/统计/版本/公告
        ├── social.yaml                   # 群/群消息/成员/私聊/通知/SSE 事件
        ├── lottery.yaml                  # 奖项/中奖记录/配置/开放状态
        └── misc.yaml                     # 玩家/崩溃/和谐反馈/视频/UC
```

合计 140，与 `api.php` 的 `case` 一一对应（脚本比对：0 缺失、0 多余、operationId 全部唯一）。
其中非内联实现按入口计入：`stream`→`sse_run()`、`captcha`→`captcha_generate()`、
`uc_*`→`UcDrive`、`player_*`→`api.php:4279-4364`。

Path 写法：`/api.php/<action>` 只是逻辑标识，真实请求是 `/api.php?action=<action>`
（OpenAPI path 不能带 query）。客户端生成器需在请求层把最后一段搬到 query。

## 1. 信封、HTTP、鉴权（隐式行为）

1. **成功 msg 不是 "ok"**。`json_out()` 默认 `msg=''`，只有 `player_query` 的缓存命中返回
   `"ok"`、上游失败但有旧缓存返回 `"cached"`。判断成功只看 `code === 0`。
2. 失败响应**没有 `data` 键**（`json_error` 只输出 code/msg）。
3. HTTP 状态与 code 的关系：`json_error($msg, $code=1)` 在 code 不是 400–599 时一律落
   HTTP 400；所以参数错误是 `HTTP 400 + code 1`。401/403/404/429/500/502 的 HTTP 与 code 相同。
   `default` 分支是 `HTTP 404 + code 404`。
   **例外**：PHP 致命错误由 `register_shutdown_function` 返回 `HTTP 500 + code -1`；
   普通异常被 `catch (Throwable)` 捕获后是 `HTTP 500 + code 500`。
4. **401 的 msg 有两种，客户端不能按文案分支**：
   - `require_admin()`：完全没带 token → `未登录`；token 查不到/用户禁用 → `登录已失效`。
   - `current_user_or_401()` / SSE：没有 token 也直接 `登录已失效`。
5. **403 的 msg**：admin 接口非管理员是 `没有权限, 仅管理员可操作`；
   登录封禁是 `账号已被封禁, 请联系管理员`；发言/私聊封禁是 `你已被封禁`；
   禁言是拼接文案 `你已被禁言 (剩余…), 原因: …`；撤回无权是 `没有权限撤回这条消息`。
6. **token 形态**：`bin2hex(random_bytes(32))`，64 位小写 hex，不是 JWT。
   登录同时写 `users.token` 与 `sessions`（多设备）；`logout` 只删当前 sessions 行。
   服务端在 `current_user`/`require_admin`/`is_admin` 里兼容 `?token=` 与 body `token`。
7. **`logout` 不读 Authorization 头**：它只 `param('token')`。只带 Bearer 头调用会返回成功
   但什么都不删（api.php:2551-2558）。
8. **服务端不校验 HTTP method**：`param()` 的顺序是 JSON body → POST → GET。本契约按
   “写 POST、读 GET”描述，但 GET 带参数、POST 用 query 在服务端都能跑。
9. `player_report` 不是用户鉴权，用 `X-Report-Key`（或 `key` 参数）比对
   `settings.player_report_key`；失败是 `HTTP 401 + code 401`。
10. CORS 对所有响应发 `Access-Control-Allow-Origin: *`，OPTIONS 直接 204。
11. 所有时间都以 `Asia/Shanghai` 计算，返回 `"YYYY-MM-DD HH:MM:SS"` 字符串，无时区后缀。
    唯一 Unix 秒是 `uc_status.login_time`。
12. 201/204 等其它成功状态不会出现：成功一律 200。
13. **`stats` 原契约误标为普通登录可读，已按 PHP 的 `require_admin()` 更正**（2026-12，B4）：
    `api.php` 的 `case 'stats'` 第一行就是 `require_admin()`，普通用户应 403。OpenAPI 早期只写了
    `BearerAuth`，生成表把它当成 `AuthRequired + Admin:false`；现在已在 `paths/base.yaml` 标
    `x-admin: true`，Go 侧 `ActionSpec.Admin` 改为 `true`，handler 也保留 403 兜底。

## 2. 同一字段在不同 action 里命名/类型不一致

| 字段 | 不一致点 | 位置 |
|---|---|---|
| `user_id` | 私聊消息 `PmMessage.user_id` 是**发送者**（DB `from_user`），接收者是 `to_user`；管理端 `AdminPmMessage` 又改叫 `from_user`/`to_user` | pm_messages / admin_pm_messages |
| `role` | 群成员接口的 `role` 被覆写成**群角色** `owner/admin/member`；全站角色在 `global_role`；群消息里的 `role` 才是全站角色 | social_group_members / admin_group_members / social_messages |
| `has_more_before` | `social_messages` 返回 **bool**；`pm_messages` 返回 **int 0/1** | 两接口 |
| `id` | 多数显式 `(int)`；`categories.*`、`banners.sort_order/is_active`、`apps.category_id/sort_order/is_active`、`pan_links.id`、`parent_pack.id`、`social_group.admins.id`、`stats.top_links.id/cnt`、`crash_reports.id`、`harm_reports.id/app_id/status`、`admin_notification_list.id/user_id/is_read` 未转换（类型未确定，见 §5） | 见 §5 |
| `nickname` | `user_public()` 可能是空串；`user_brief()`/群消息/后台列表会回退成 username；群消息再兜底 `用户<id>` | user_me / 社交 / 后台 |
| `tags` | DB 是逗号分隔字符串，响应一律数组；`admin_user_tags_set` 输入字符串、输出数组 | admin_user_tags_set |
| `left` | 奖项库存（`AdminLotteryPrize.left`）、抽奖剩余次数（`lottery_draw.left`）、退群标记（`social_group_leave.left=1`）含义完全不同 | 抽奖 / 社区 |
| `unread` | 群未读条数、通知未读总数、私聊总未读，各自独立 | 社区 / 通知 / 私聊 |
| `status` | 卡密是字符串 `used/unused`；和谐反馈原始行是数字 0/1 | admin_lottery_codes / harm_reports |
| `mode` | 公告 `daily/every`、视频清理 `over_limit/all`、活动重置 `quota/daily/activity`，字符串但语义无关 | 各自 |
| `time_text` | 只有 `HH:MM`，没有日期；跨天消息无法区分 | social_messages |
| `size_mb` | `version` 是 number（可能 null）；`version_update` 入参 number；`uc_import.apk.size_mb` number | 版本 / UC |
| `code` | 抽奖卡密是字符串；HTTP 业务码叫 `code`；UC 上游也返回 `code`（不透传） | lottery / envelope |
| `mine` | 只有私聊消息有（0/1），群消息用 `user_id == my_id` 判断 | pm |
| `record` | 玩家战绩是上游任意 JSON，可能是对象也可能是数组 | player_* |
| `video_size` | 群/私聊消息响应有；`SocialLastMessage`（群列表 last_message）**没有** | social_groups |

## 3. 响应结构随条件变化

### 3.1 顶层是数组，不是 `{list,total}`

`categories`、`apps`、`banners`、`contributors`、`contributor_apps`、`crash_reports`、
`harm_reports`。客户端不能统一按 `data.list` 解析。

### 3.2 有 `list` 但没有分页/total

`social_groups`、`admin_groups`（`{list}`）；`admin_lottery_prizes`（`{list}`）。
`pm_conversations` 有 `list` 和 `total_unread`，但**固定最多 200 条、无分页参数**。

### 3.3 `data` 为 `null` 的成功响应

`user_password`、`admin_user_delete`、`logout`、`category_update`、`category_delete`、
`app_update`、`app_delete`、`link_update`、`link_delete`、`banner_update`、`banner_delete`、
`version_update`、`about_config_set`、`notice_set`、`crash_report`、`harm_report`、
`harm_report_delete`、`harm_report_status`、`comment_delete`、`contributor_update`、`contributor_delete`、
`uc_logout`。Flutter 侧不能假设 `data` 非空。

### 3.4 条件化字段/分支

- `apps` / `app_detail`：`contributor_qq` **只在管理员请求时存在**；`include_inactive=1`
  也只对管理员生效，普通请求强制只看上架。
- `pm_messages`：`conv_id`/`user_id` 都没给或会话不存在时**不是错误**，返回 200：
  `{conv_id:0, other:null, list:[], has_more_before:0, unread:0, first_unread_id:0, my_id}`。
- `app_detail`：`parent_pack` 是对象或 `null`；`pan_links`/`pack_items` 可能空数组。
- `notifications`：`unread_by_type` 只含未读类型，可能 `{}`；`total` 受 `unread_only` 影响，
  `unread` 始终是全量未读。
- `lottery_info`：`show_prizes=0` 时 `prizes=[]`；`my_today_left`/`my_week_left`/`daily_total_left`
  为 `-1` 表示不限；`my_quota` 是**扣除后剩余**（>=0），不是配置的 `per_user_limit`。
- `lottery_window_state`：`reason` 五个值（`open/disabled/before_start/after_end/outside_window`）；
  `text` 只在启用时段时非空；`next_open_at`/`next_close_at` 可能空串；`open`/`my_allowed` 是 bool。
- `admin_video_config_get` / `admin_video_config_set` / `admin_video_usage` 三个结构都不同：
  前者是配置平铺 + `usage` + `server_upload_max_mb`；set 是配置 + `usage`（无 server 上限）；
  usage 是占用 + `total_mb`/`max_mb`/`config`/`server_upload_max_mb`。
- `admin_notification_delete`：`id<=0` 时清空全表并返回 `{ok, cleared:true}`；否则 `{ok}`。
- `admin_lottery_activity_reset`：`mode=daily` 提前返回，`draws_deleted/codes_released/notices_deleted` 都是 0。
- `admin_user_save` 返回 `User`（无抽奖字段）；`admin_users` 列表项是 `AdminUser`（多 3 个抽奖字段）。
- `uc_status`：未登录只有 `{logged_in:false}`；登录后才有 `login_time/nickname/account/cookie_len`。
- `uc_qr_poll`：`state=ok` 才有 `nickname`；`waiting/scanned` 可能有 `uc_status`/`msg`。
- `version`：settings 没有 `latest_version` 行时，`force_update`/`size_mb`/`release_date` 是 **null**
  （PHP 未定义变量，warning 被 `error_reporting` 抑制）。
- `admin_lottery_prize_save`：新建返回 `{id}`，更新返回 `{id, weight}`。
- `pm_send`：`client_msg_id` 幂等命中时返回旧消息的 `{id, conv_id, created_at}`（created_at 是 DB 值）；
  新发送的 `created_at` 是 `date()` 生成的当前秒。

### 3.5 其它影响解析的差异

- `social_send` 的 `at` 是数组；入参可以是数组或逗号/空格分隔字符串，服务端会去重、剔除自己。
- `at_users` 用 `0` 表示“所有人”，所以 `at` 数组里可能出现 0。
- `app_create` 的 `screenshots` 服务端**原样入库**，客户端必须传 JSON 数组字符串；
  传数组不是契约（行为未定义，可能 500）。
- `admin_user_tags_set` 的 `tags` 必须传字符串；传数组会被 PHP 转成 `"Array"`。
- `admin_notification_list` 返回的是**原始 notifications 行**，不是 `Notification` schema：
  额外有 `nickname/username/user_name`，且 `id/user_id/is_read` 类型未确定。
- `social_group_public` 的 `member_count` 实际取 `social_group_members` 计数；
  `admin_groups` SQL 里按消息去重算的 `member_count` 会被覆盖。`message_count` 才来自消息表。
- `social_group_members` 的 `member_count` 是成员表计数；`social_group_images` 的 `total` 是
  图片消息数（不是全部消息）。
- `app_detail.pan_links` 只含 `is_active=1` 的链接，且 `password` 明文返回（`link_click` 同样）。

## 4. 分页与游标

### 4.1 page/page_size（1-based，返回 `page/page_size/total`）

| action | 默认 page_size | 上限 | 额外字段 |
|---|---:|---:|---|
| admin_users | 20 | 100 | — |
| notifications | 20 | 50 | `unread`, `unread_by_type` |
| lottery_records | 20 | 50 | — |
| social_group_images | 30 | 60 | `has_more` |
| social_group_members | 30 | 60 | `is_member`, `member_count` |
| admin_group_members | 30 | 60 | — |
| admin_social_messages | 20 | 100 | — |
| admin_notification_list | 20 | 100 | — |
| admin_lottery_codes | 20 | 100 | `unused`, `used`（全站计数，不受筛选影响） |
| admin_lottery_draws | 20 | 100 | — |
| admin_pm_conversations | 20 | 100 | — |
| admin_pm_messages | 20 | 100 | — |
| comments | 20 | 50 | `avg_rating`、`my_comment` |
| comment_admin_list | 20 | 100 | `is_deleted`、`app_name`（含已删除） |

排序：以上除 `social_group_members`/`admin_group_members`（角色 → joined_at ASC）外，基本是 id DESC；
`admin_users` 是 id ASC。

### 4.2 limit + 游标（返回按 id ASC，无 total）

`social_messages` 与 `pm_messages`：

- 参数：`limit` 默认 30，clamp 1–50；`before_id`、`after_id`、`around_id` 默认 0。
- `before_id`：`id < before` 取 limit 条，反转成 ASC。
- `after_id`：`id > after` 取 limit 条，ASC。
- 都不给：最新 limit 条，反转成 ASC。
- **`around_id` 语义不同**：
  - `social_messages`：目标前后各 `half = max(5, floor(limit/2))` 条（`id <= around` 取 half，
    `id > around` 取 half），合并 ASC。
  - `pm_messages`：**只取 `id <= around` 的最近 limit 条**（含目标），不包含目标之后的消息。
- `social_messages` 返回 `has_more`（本页条数 >= limit）与 `has_more_before`（bool）。
  `around` 模式下条数约 `2*half`，`has_more` 可能误报。
- `pm_messages` 只返回 `has_more_before`（int 0/1），没有 `has_more`。

### 4.3 无分页

`categories`、`apps`、`banners`、`contributors`、`crash_reports`（LIMIT 100）、
`harm_reports`（LIMIT 200）、`social_groups`、`admin_groups`、`admin_lottery_prizes`、
`pm_conversations`（LIMIT 200）。

## 5. 无法从代码确定的字段（未确定，不编）

这些字段直接来自 `SELECT *` / 聚合，PHP **没有显式类型转换**；JSON 里是 number 还是 string
取决于 PDO 驱动（本项目线上是 mysqlnd，通常整数列为 number）。Schema 里用 `[integer, string]`
表示未确定：

- `categories`：`id`、`parent_id`、`sort_order`
- `apps`：`category_id`（含 null）、`sort_order`、`is_active`、`new_until`（含 null）、
  `description`（含 null）、`category_name`/`category_color`（含 null）
- `app_detail`：`pan_links[].id`、`parent_pack.id`
- `banners`：`sort_order`、`is_active`
- `social_group.admins[].id`
- `stats.top_links[].id`、`stats.top_links[].cnt`
- `crash_reports`：`id`
- `harm_reports`：`id`、`app_id`、`status`
- `admin_notification_list[].id/user_id/is_read`
- `player_profile.record`：上游 JSON 结构（对象或数组）

其余说明：

- `uc_import.apk.version_code` 已确认是 **int**（apk.php 里 `(int)$data`，默认 0），不属于未确定。
- `apps.screenshots` 若是坏 JSON，服务端解码成 `[]`，不是未确定。
- `version` 的三个 null 字段是**条件性**（没有配置行），不是类型未确定。
- 数据库结构：`schema.sql` 没有 social/pm/lottery/video/email_codes/group_members/tags 等表，
  这些列定义在 `tools/install_*.php`（已逐个读过并对齐 schema）。**本机没有 PHP 和 MySQL**，
  `schema.sql` 未导入临时库实测；字段类型以 SQL/迁移脚本声明为准。

## 6. 客户端实现坑（读代码时发现）

1. **找回密码链路已补齐**：`send_code?purpose=reset` 发出的验证码由 `reset_password` 消费
   （`email` + `code` + `new_password`）。验证码标记已用、改密码、清空 `users.token`、删除该用户
   全部 sessions 在同一事务里完成，失败回滚后验证码仍可重试；成功后所有设备都需重新登录。
   同一邮箱 10 分钟内验证码错误累计 5 次后锁定，需重新获取验证码。
2. **图形验证码一次性且“输错也作废”**：`captcha_check()` 在比较 code **之前**就把 `used=1`。
   用户填错一次必须重新取图。
3. **`logout` 必须把 token 放 body/query**；Authorization 头对它无效（见 §1.7）。
4. **`social_send` 必须先加入群**：非管理员未加入 → 403 `请先加入群聊再发言`。
   群里所有历史用户可能已被 `install_group_members.php` 回填为成员。
5. **群消息/群相册/群成员接口不校验成员身份**：任何登录用户可读任意群的 `social_messages`；
   `social_group_images`、`social_group_members` 游客也能读。客户端不要假设“看不到=没权限”。
6. **SSE 把所有群的消息推给所有连接用户**：`sse_run()` 的群查询只按 `id > 游标` 和
   `user_id <> me` 过滤，**没有群成员/群 id 过滤**（api.php:3875-3881）。客户端必须按
   `group_id` 自己过滤；这也是隐私问题（见 §7）。
7. **SSE 游标参数名是 `pm_id`/`group_id`，但值是消息 id**，不是用户 id/群 id。`<=0` 表示从
   当前最大 id 开始，不重放历史。25 秒后 `event: bye` 断开，`retry: 2000`；心跳是注释行
   `: hb`（EventSource 不触发 onmessage）。重连要带最后收到的消息 id。
8. **SSE 不推自己发的消息**（`from_user == me` / `user_id <> me` 跳过），本地要自己回显。
9. **私聊 2 秒限速是跨会话的**：按 `from_user` 最后一条消息算，不只是当前会话。
   群消息限速按 `user_id + group_id`。
10. **图片/视频地址强校验**：`image`/`video` 必须以前缀
    `https://fengling.cn-nb2.rains3.com/chat/` 开头，否则 400。不能传外链。
11. **视频开关**：`video_config.enabled=0` 时上传和发送都报错；`pm_send`/`social_send` 还会
    检查 `social_*_messages.video` 列是否存在，迁移没跑时报“服务端未完成视频迁移”。
12. **`pm_messages` 的 `user_id` 是发送者**，不是“对方”；对方在 `other`。
13. **`pm_conversations` 固定 200 条**：低活跃会话可能在 200 名之外，客户端不能假设列表完整。
14. **`pm_send` 用 `to_user` 或 `conv_id`**；用 `user_id` 查历史不会创建会话，首次发送才创建。
15. **`stream` 未登录返回 JSON 401**，不是 SSE；客户端要按 content-type 判断。
16. **`player_query` 的 `qiu_id`/`uid` 是字符串**（`uid` 是账号 id，`rank` 才是排名）。
17. **`admin_group_save` 要传群头像必须用 multipart 的 `icon_file`**；纯 JSON 不能传文件。
18. **`upload` 与 `upload_apk` 不同**：前者 `type=apk` 才收 APK（200MB），返回
    `{url, filename, size}`；后者只收 .apk，返回 `{url, size}`，且对象 key 精确到秒
    （同一秒上传会覆盖）。
19. **`about_config_set` 是覆盖式**：没传的字段会存空串，不是“留空不改”。
20. **`notice_set` 的 `mode` 不校验**，传什么存什么；客户端应按 `daily/every` 自己约束。
21. **`admin_notification_delete` 的 `id<=0` 会清空全站通知**；`admin_social_message_clear`
    不带参数会清空全部群消息。客户端别把 0/空当“无操作”。
22. **`admin_lottery_codes_delete`**：默认 `status=unused`；`status=all` 会连同中奖记录一起删，
    且要求 `prize_id>0`；`prize_id=0 + unused` 会删所有奖项的未使用卡密。
23. **`admin_lottery_activity_reset`**：`mode=activity` 默认 `release_codes=1`、
    `clear_notices=1`，会退卡密、删卡密通知、删全部中奖记录。
24. **`weight=0` 并不会“不参与”**：读取/展示/抽奖都把 `<=0` 当 100（api.php:1585、1981、5097）。
25. **抽奖剩余次数**：`my_quota`/`left` 是扣除后的剩余（>=0）；`my_today_left`/`my_week_left`/
    `daily_total_left` 的 `-1` 才表示“不限”。两者语义不同。
    **`per_user_limit=0` 表示 0 次（不能抽），不是不限**；`daily_limit`/`week_limit`/
    `daily_total_limit` 的 0 才是不限（api.php:5066-5075）。
26. **`social_group_members` 的 `role` 是群角色**；判断全站管理员用 `is_admin` 或
    `global_role == "admin"`。
27. **`user_profile` 的 `nickname` 已回退 username**，而 `user_me` 的 `nickname` 可能为空串。
28. **`apps` 的 `pack_id=0` 是筛选条件**（查 pack_id=0 的项），不是“不筛选”；不传才是全部。
29. **`app_detail` 的 `pan_links[].password` 与 `link_click` 的 `password` 是明文**（产品设计）。
30. **`version` 的 `size_mb` 可能是 null 或 0**；`force_update` 也可能是 null。不要直接做算术。
31. **`uc_cookie_set` 即使 `verified=false` 也会保存 Cookie**；必须自己看 `verified`。
32. **`uc_import` 可能 `code=0` 但 `errors` 非空**（部分成功）；`images` 最多 15 张。
33. **`admin_video_*` 三个响应结构不同**（见 §3.4），不要共用一个模型。
34. **`notifications[].link` 是深链**：`msg:<gid>:<mid>`、`pm:<conv>:<mid>`、`notice:<gid>`，
    可能为空串；客户端要自己解析。
35. **`social_messages` 的 `time_text` 只有 HH:MM**，跨天列表不能用它排序/分组。
36. **`contributors` 公开接口不含 QQ 号**；`avatar` 是 q1.qlogo.cn 拼接地址。
37. **`categories` 删除不级联 apps**：被删分类下的软件 `category_id` 变孤儿，`category_name` 为 null。
38. **`admin_group_save` 更新是“半覆盖式”**：只有 `name`/`notice` 有“未提交沿用原值”，
    `all_muted` 只有显式提交才写；`icon`/`description`/`sort_order`/`is_active` 未提交时
    会用默认值（空串/0/1）覆盖。只改排序时务必把现有 icon/description 一起回传。
39. **`admin_user_save` 更新时空字符串=沿用旧值**：`username`/`nickname`/`email`/`bio`
    传 `""` 不会清空，而是保留原值（api.php:426-429）；`user_update` 才是“传空就清空”。
40. **`admin_user_save` 新建用户 `email_verified=0`**，而公开 `register` 是 1
    （注册必须邮箱验证码）。
41. **卡密 `code` 全表唯一**（`lottery_codes` 的 `uk_code`）：不同奖项也不能用同一个卡密；
    导入时跨奖项重复会计入 `duplicate`。
42. **`admin_lottery_codes_delete` 的 `status` 只认 `all`**：除 `all` 外任何值（包括 `used`）
    都走“删除未使用卡密”分支（api.php:2104-2118），不是“删除已使用”。
43. **`admin_lottery_codes` 的 `status` 只认 `unused`/`used`**：其它值等于不过滤，返回全部。
44. **`updated`/`users` 是 PDO `rowCount()`**：默认统计“实际变化行”，值本来就相同的用户
    不计入，所以 `admin_lottery_quota_all` / `_reset_all` / `_activity_reset` 的数字可能小于
    实际用户数。
45. **`version` 没有配置行时默认 `version="1.0.0"`、`update_mode="internal"`**，其余空串/null。
46. **`admin_lottery_config_set` 的 `windows_enabled=0` 不会清空 `windows`**，只是让时段失效；
    再次启用会恢复原时段。
47. **SSE 游标是全局消息 id**（`MAX(id)` 来自整张 `social_messages`/`social_pm_messages`），
    不是群内序号或会话内序号；重连时必须回传最后收到的事件 id。
48. **`version.apks` 是按 ABI 拆包后的可选数组**（2026-12，1.1.30 起）：缺失时客户端只能用
    `url`；有值时按 `abi` 选包，非空但无匹配项必须报「当前设备架构暂无安装包」，不能退回
    `url`（会下错架构）。`url` 仍保留给旧客户端，发布时指向 arm64-v8a；`version_update`
    在只提交 `apks` 时会自动把 `url` 补成 arm64 那一项。`size` 是字节，`sha256` 可选，
    客户端下载后校验，不匹配则删除安装包。

49. **`comment_add` 是 UPSERT，且 60 秒限频按“最后一次提交时间”算**：同一用户对同一 app
    只有一条评论（`app_comments.uk_app_user` 唯一键，并发也不会写出两条）；再次提交会覆盖
    content/rating、取消软删除，并把 `created_at` 刷新为当前时间（所以评论里的 created_at 是
    “最后编辑时间”，不是首次发表时间）。任意评论提交后 60 秒内的下一次提交（含编辑）都是 429。
    客户端「编辑」按钮建议提示这一点，或直接复用同一个 `my_comment.id`。

## 7. 现存安全问题（只列出，未修改）

1. **对象存储密钥硬编码在源码**：`api.php:44-45` 有 `S3_ACCESS_KEY` / `S3_SECRET_KEY`
   （还有 bucket/endpoint），任何能读仓库的人都能拿到写权限。
2. **SSE 群消息越权**：`stream` 把任意群的新消息推给所有已登录连接（无成员校验）。
3. **群消息读取不校验成员**：`social_messages`、`social_group_images` 对任意登录用户开放。
4. **登录无频率限制/锁定**：只有邮箱验证码有 60 秒/每日 10 条/IP 每小时 20 条限流。
5. **token 无过期**，且 `users.token` 与 `sessions` 双写；只有 logout 删当前会话。
6. **`logout` 忽略 Authorization 头**（功能缺陷，也意味着只带头的客户端“假退出”）。
7. **`link_click` 匿名且无限流**，可无限刷 `apps.download_count`/`clicks`，污染 stats。
8. **`crash_report` 匿名无限流**，可刷爆 `crash_reports` 表。
9. **`admin_notification_delete`（id<=0）与 `admin_social_message_clear`（无参）是“无确认清空”**，
   服务端直接执行，误操作不可恢复。
10. **`admin_lottery_codes_delete?status=all` 会删中奖记录**（不可恢复）。
11. **`player_query` 的上游 URL 由管理员配置**，服务端用 `file_get_contents` 请求任意 http(s)
    地址（带自定义 headers），存在 SSRF 面。
12. **`upload` 只按扩展名判定类型**（图片后续有 GD 校验，APK 无内容校验）；
    `upload_apk` 也只检查扩展名。
13. **`upload_apk` 的对象 key 精确到秒**（`apk/fengling_<Ymd_His>.apk`），同秒上传互相覆盖。
14. **`require_admin`/`current_user` 接受 query `token`**：token 可能进 nginx/代理日志与 Referer。
15. **删除接口不级联**：`admin_user_delete` 不清 social/pm/notifications/reads；
    `admin_group_delete` 不清 members/reads/mutes；`app_delete` 不清 clicks。
16. **`category_update` 只禁止父分类指向自己**，没有检查父分类是否存在，也没有阻止多级循环。
17. **`weight=0` 语义与注释相反**：注释说“0=不参与”，实际按 100 参与（见 §6.24）。
18. **`pm_conversations` 对每个会话单独查最后一条消息（N+1）**，200 条会话最多 200 次查询；
    `apps` 列表在 foreach 里对每条调用 `is_admin()`（无缓存，逐条查库）。
19. **`is_admin()` 在 `apps`/`app_detail` 循环里重复查 sessions/users**，大列表会放大查询数。
