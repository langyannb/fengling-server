# 系统设置清单（settings）

- 存储：`settings` 表，键名 `group.field`；`secret` 类型用 Laravel `Crypt` 加密。
- 后台：`/manage/settings`；`/config.json` 只输出「公开=是」的字段。
- 默认值取自 `app/Support/Settings.php` 的 `SCHEMA`。

## site（站点）
| key | 默认 | 含义 | 公开 |
|---|---|---|---|
| site.site_name | 风铃分享库 | 站点名 | 是 |
| site.site_logo | 空 | Logo URL | 是 |
| site.site_url | http://43.248.184.131:9845 | 站点地址 | 是 |
| site.icp | 空 | 备案号 | 是 |
| site.footer_text | 空 | 页脚文案 | 是 |
| site.contact_email | 空 | 联系邮箱 | 是 |
| site.min_app_version | 空 | 最低客户端版本 | 是 |
| site.maintenance_message | 空 | 维护公告 | 是 |

## register（注册）
| key | 默认 | 含义 | 公开 |
|---|---|---|---|
| register.enabled | 1 | 开放注册 | 是 |
| register.require_email | 1 | 邮箱必填+验证码 | 是 |
| register.require_captcha | 1 | 图形验证码 | 是 |
| register.invite_policy | optional | none/optional/required 邀请码策略 | 是 |
| register.default_role | user | 新用户默认角色 user/admin | 否 |
| register.username_min | 3 | 用户名最短 | 是 |
| register.username_max | 20 | 用户名最长 | 是 |
| register.password_min | 6 | 密码最短 | 是 |

## security（安全/发信）
| key | 默认 | 含义 | 公开 |
|---|---|---|---|
| security.captcha_enabled | 1 | 图形验证码总开关 | 否 |
| security.login_max_attempts | 0 | 登录失败次数（0=不限） | 否 |
| security.login_lock_seconds | 0 | 登录锁定时长（秒） | 否 |
| security.send_code_interval | 60 | 发码最短间隔（秒） | 否 |
| security.send_code_daily | 10 | 每个邮箱每日发码上限 | 否 |
| security.send_code_ip_hourly | 20 | 每 IP 每小时发码上限 | 否 |
| security.email_code_ttl_minutes | 5 | 邮箱验证码有效期（分钟） | 否 |
| security.captcha_ttl_seconds | 180 | 图形验证码有效期（秒） | 否 |

> token 当前无过期时间（users.token 长期有效），因此没有 token TTL 设置。

## mail（邮件）
| key | 默认 | 含义 | 公开 |
|---|---|---|---|
| mail.enabled | 0 | 启用 SMTP | 否 |
| mail.host | 空 | SMTP 主机 | 否 |
| mail.port | 465 | SMTP 端口 | 否 |
| mail.secure | ssl | ssl/tls/none | 否 |
| mail.username | 空 | SMTP 账号 | 否 |
| mail.password | 空 | SMTP 密码（加密） | 否 |
| mail.from_address | 空 | 发件地址 | 否 |
| mail.from_name | 风铃分享库 | 发件人名称 | 否 |

## points（积分/签到/邀请）
| key | 默认 | 含义 | 公开 |
|---|---|---|---|
| points.checkin_enabled | 1 | 启用签到 | 否 |
| points.checkin_base | 10 | 签到基础积分 | 否 |
| points.checkin_streak_bonus | 2 | 连续签到每天递增 | 否 |
| points.checkin_max_bonus | 50 | 连续奖励上限 | 否 |
| points.invite_inviter | 50 | 邀请人奖励 | 否 |
| points.invite_invitee | 30 | 被邀请人奖励 | 否 |
| points.invite_ip_limit | 5 | 同 IP 24h 绑定上限（0=不限） | 否 |
| points.invite_daily_cap | 20 | 邀请人每日邀请上限（0=不限） | 否 |
| points.invite_bind_days | 7 | 注册后补填邀请码时限（天） | 否 |
| points.signup_quota | 1 | 注册时赠送的抽奖次数 | 否 |
| points.per_yuan | 100 | 自定义充值每元兑换积分 | 是 |

## payment（易支付）
| key | 默认 | 含义 | 公开 |
|---|---|---|---|
| payment.enabled | 0 | 启用支付 | 是 |
| payment.mode | api | api=mapi.php 二维码；submit=表单跳转 | 是 |
| payment.pid | 10001 | 商户 PID | 否 |
| payment.key | 空 | 商户密钥（加密） | 否 |
| payment.gateway | https://zf.xiao-jie.cn/xpay/epay/submit.php | 网关地址 | 否 |
| payment.methods | alipay,wxpay | 支付方式 | 是 |
| payment.notify_url | http://43.248.184.131:9851/api/pay/notify | 异步通知 | 否 |
| payment.return_url | http://43.248.184.131:9851/ | 同步返回 | 否 |
| payment.allow_custom_amount | 1 | 允许自定义充值金额 | 是 |
| payment.min_amount_cents | 100 | 自定义最小金额（分） | 是 |
| payment.max_amount_cents | 100000 | 自定义最大金额（分） | 是 |

## upload（上传）
| key | 默认 | 含义 | 公开 |
|---|---|---|---|
| upload.image_max_mb | 10 | 图片最大 MB | 是 |
| upload.image_max_width | 1600 | 图片压缩宽度 | 否 |
| upload.image_quality | 82 | 图片压缩质量 1-100 | 否 |
| upload.apk_max_mb | 200 | APK 最大 MB | 是 |
| upload.video_max_mb | 100 | 视频最大 MB | 是 |
| upload.video_total_mb | 600 | 视频总容量 MB | 是 |
| upload.video_keep_days | 0 | 视频保留天数（0=永久） | 是 |
| upload.video_max_duration | 3600 | 视频最长秒数 | 是 |

## content（内容限制）
| key | 默认 | 含义 | 公开 |
|---|---|---|---|
| content.comment_max_length | 1000 | 评论最大字数 | 是 |
| content.chat_max_length | 500 | 群聊/私聊消息最大字数 | 是 |
| content.nickname_max | 20 | 昵称最大字数 | 是 |
| content.bio_max | 100 | 简介最大字数 | 是 |
| content.group_name_max | 20 | 群名最大字数 | 是 |
| content.group_desc_max | 100 | 群简介最大字数 | 是 |
| content.group_notice_max | 500 | 群公告最大字数 | 是 |
| content.notice_max | 5000 | 系统公告最大字数 | 否 |
| content.tag_max | 10 | 用户标签单个最大字数 | 否 |

## feature（功能开关）
| key | 默认 | 含义 | 公开 |
|---|---|---|---|
| feature.video_enabled | 1 | 视频消息 | 是 |
| feature.comments_enabled | 1 | 评论 | 是 |
| feature.comments_need_review | 0 | 评论需审核 | 是 |
| feature.lottery_enabled | 1 | 抽奖 | 是 |
| feature.social_enabled | 1 | 社交 | 是 |
| feature.harm_report_enabled | 1 | 和谐反馈 | 是 |
| feature.download_requires_login | 0 | 下载链接需登录 | 是 |

## links（关于/联系）
| key | 默认 | 含义 | 公开 |
|---|---|---|---|
| links.qq_group | 空 | QQ 群 | 是 |
| links.qq_channel | 空 | QQ 频道 | 是 |
| links.qq_url | 空 | 加群链接 | 是 |
| links.website | 空 | 官网 | 是 |
| links.github | 空 | GitHub | 是 |
| links.feedback | 空 | 反馈地址 | 是 |
| links.donate | 空 | 捐赠链接 | 是 |
| links.banner_text | 空 | 关于页标题 | 是 |
| links.banner_sub | 空 | 关于页副标题 | 是 |
| links.app_name | 空 | 应用名 | 是 |
| links.intro | 空 | 简介 | 是 |

## lottery（抽奖展示）
| key | 默认 | 含义 | 公开 |
|---|---|---|---|
| lottery.show_stock | 0 | 客户端是否显示奖品剩余份数 | 是 |

## 非 `settings.*` 的运营配置
| key | 含义 | 公开 |
|---|---|---|
| notice | 公告 JSON：enabled/mode/content | 是（转纯文本） |
| video_config | 视频开关/单条上限/总容量/保留天数/自动清理 | 部分 |
| lottery_config | 抽奖标题、每人/每日/每周上限、冷却、时段、文案等 | 部分 |
| player_api | 播放器查询上游 URL/headers | 否 |
| player_report_key | 客户端上报密钥 | 否 |
| user_tag_presets | 用户标签预设数组 | 否 |
