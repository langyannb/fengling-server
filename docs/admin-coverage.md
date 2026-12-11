# 旧站 admin_* 覆盖表（2026-12-11）

新后台 = `server/routes/api.php` + `server/app/Http/Controllers/Api/*`。

| 旧 action | 新端点 | 状态 |
|---|---|---|
| admin_group_delete | DELETE /api/admin/groups/{id} | 有（解散保留聊天记录，旧版删消息） |
| admin_group_member_remove | DELETE /api/admin/groups/{id}/members/{userId} | 有（本轮新增） |
| admin_group_members | GET /api/admin/groups/{id}/members | 有（本轮新增） |
| admin_group_save | PUT /api/admin/groups/{id} | 有（仅编辑，无新建） |
| admin_groups | GET /api/admin/groups | 有 |
| admin_lottery_activity_reset | POST /api/admin/lottery/activity/reset | 有 |
| admin_lottery_codes | GET /api/admin/lottery/codes | 有 |
| admin_lottery_codes_delete | DELETE /api/admin/lottery/codes/{id}；POST /api/admin/lottery/codes/clear | 有 |
| admin_lottery_codes_import | POST /api/admin/lottery/codes/import | 有 |
| admin_lottery_config_get | GET /api/admin/lottery/config | 有（仅客户端实际字段） |
| admin_lottery_config_set | PUT /api/admin/lottery/config | 有（时段/日上限等旧字段未开放） |
| admin_lottery_draws | GET /api/admin/lottery/draws | 有 |
| admin_lottery_prize_delete | DELETE /api/admin/lottery/prizes/{id} | 有 |
| admin_lottery_prize_save | POST/PUT /api/admin/lottery/prizes | 有 |
| admin_lottery_prizes | GET /api/admin/lottery/prizes | 有 |
| admin_lottery_quota_all | POST /api/admin/lottery/quota/all | 有 |
| admin_lottery_quota_reset | POST /api/admin/lottery/users/{id}/reset-quota | 有 |
| admin_lottery_quota_reset_all | POST /api/admin/lottery/quota/reset-all | 有 |
| admin_lottery_quota_set | PUT /api/admin/lottery/users/{id}/quota | 有 |
| admin_lottery_window_preview | — | 缺（抽奖已验收，未补） |
| admin_notification_delete | DELETE /api/admin/notifications/{id} | 有（不支持 id=0 清空全部） |
| admin_notification_list | GET /api/admin/notifications | 有 |
| admin_notify_send | POST /api/admin/notifications | 有 |
| admin_player_api_get | GET /api/admin/player/api | 有（本轮新增） |
| admin_player_api_set | PUT /api/admin/player/api | 有（本轮新增） |
| admin_player_cache_delete | DELETE /api/admin/player/cache/{qiuId} | 有（本轮新增） |
| admin_player_cache_set | POST /api/admin/player/cache | 有（本轮新增） |
| admin_player_report_key_get | GET /api/admin/player/report-key | 有（本轮新增） |
| admin_player_report_key_set | PUT /api/admin/player/report-key | 有（本轮新增） |
| admin_pm_clear | DELETE /api/admin/pms/{id} | 有（本轮新增） |
| admin_pm_conversations | GET /api/admin/pms | 有 |
| admin_pm_message_delete | DELETE /api/admin/pms/{id}/messages/{messageId} | 有（本轮新增） |
| admin_pm_messages | GET /api/admin/pms/{id}/messages | 有 |
| admin_social_message_clear | POST /api/admin/group-messages/clear | 有（本轮新增） |
| admin_social_message_delete | DELETE /api/admin/group-messages/{id} | 有 |
| admin_social_messages | GET /api/admin/group-messages | 有 |
| admin_tag_preset_delete | DELETE /api/admin/tags/presets/{tag} | 有（本轮新增） |
| admin_tag_preset_save | POST /api/admin/tags/presets | 有（本轮新增） |
| admin_tags | GET /api/admin/tags | 有（本轮新增） |
| admin_user_delete | DELETE /api/admin/users/{id} | 有（本轮加级联：消息/评论/通知/抽奖） |
| admin_user_mute | POST /api/admin/users/{id}/mute | 有（本轮新增） |
| admin_user_save | PUT /api/admin/users/{id} | 有（昵称/简介/标签/角色/启用；无新建/改邮箱密码） |
| admin_user_tags_set | PUT /api/admin/users/{id}/tags | 有（本轮新增） |
| admin_user_unmute | POST /api/admin/users/{id}/unmute | 有（本轮新增） |
| admin_users | GET /api/admin/users | 有 |
| admin_video_clean | POST /api/admin/video-clean | 有（本轮新增） |
| admin_video_config_get | GET /api/admin/video-config | 有（仅 enabled/max_mb） |
| admin_video_config_set | PUT /api/admin/video-config | 有（仅 enabled/max_mb） |
| admin_video_usage | GET /api/admin/video-usage | 有（本轮新增） |

结论：49 个 action，48 个有对应端点（其中 6 个语义/字段为部分），1 个缺（`admin_lottery_window_preview`，抽奖验收范围外）。
