-- 0001_init.up.sql — baseline for the Go backend.
-- Generated from schema.sql (227 lines) plus every tools/install_*.php delta.
-- No ALTER gymnastics: this file describes the final shape of a fresh database.
-- The PHP server can keep running on the same schema.
--
-- Deliberately omitted: the default admin row from schema.sql. Shipping a
-- bcrypt hash (of a redacted password) into every new deployment is a
-- credential we do not need; bootstrap the first admin out of band instead.

CREATE TABLE IF NOT EXISTS `users` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `username` VARCHAR(50) NOT NULL,
  `password` VARCHAR(255) NOT NULL,
  `nickname` VARCHAR(50) DEFAULT '',
  `email` VARCHAR(120) NULL DEFAULT NULL COMMENT '邮箱',
  `email_verified` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '邮箱已验证',
  `avatar` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像URL',
  `bio` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '简介',
  `role` VARCHAR(20) NOT NULL DEFAULT 'user' COMMENT '角色 user/admin',
  `token` VARCHAR(64) DEFAULT NULL,
  `is_active` TINYINT(1) DEFAULT 1,
  `tags` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '管理员自定义标签, 逗号分隔',
  `lottery_quota` INT NOT NULL DEFAULT -1 COMMENT '单独抽奖次数, -1=跟随活动默认',
  `lottery_reset_at` DATETIME DEFAULT NULL COMMENT '抽奖次数重置时间, 计数只看此时间之后',
  `lottery_day_reset_at` DATETIME NULL COMMENT '当天抽奖计数清零时间, 之前的记录不算今天的次数',
  `last_login_at` TIMESTAMP NULL DEFAULT NULL COMMENT '最后登录',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_username` (`username`),
  UNIQUE KEY `uk_email` (`email`),
  KEY `idx_role_active` (`role`, `is_active`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `categories` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `parent_id` INT UNSIGNED NOT NULL DEFAULT 0,
  `name` VARCHAR(50) NOT NULL UNIQUE,
  `color` VARCHAR(20) DEFAULT '#4C6FFF',
  `icon` VARCHAR(255) DEFAULT '',
  `sort_order` INT DEFAULT 0,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  KEY `idx_parent` (`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `apps` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `category_id` INT UNSIGNED DEFAULT NULL,
  `name` VARCHAR(100) NOT NULL,
  `icon` VARCHAR(255) DEFAULT '',
  `version` VARCHAR(50) DEFAULT '',
  `release_date` DATE DEFAULT NULL,
  `is_new` TINYINT DEFAULT 0,
  `new_until` DATETIME DEFAULT NULL COMMENT '「新」标到期时间, NULL=无标',
  `description` TEXT,
  `screenshots` TEXT DEFAULT NULL COMMENT '介绍图片 JSON 数组',
  `contributor_qq` VARCHAR(20) DEFAULT '',
  `package_name` VARCHAR(100) DEFAULT '',
  `download_count` INT UNSIGNED DEFAULT 0,
  `rating` DECIMAL(2,1) DEFAULT 0.0,
  `sort_order` INT DEFAULT 0,
  `pack_id` INT DEFAULT NULL COMMENT '指向父整合包, NULL=独立软件',
  `is_top` TINYINT DEFAULT 0,
  `is_featured` TINYINT DEFAULT 0,
  `is_active` TINYINT(1) DEFAULT 1,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  KEY `idx_category` (`category_id`),
  KEY `idx_active` (`is_active`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `pan_links` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `app_id` INT UNSIGNED NOT NULL,
  `pan_type` VARCHAR(20) DEFAULT 'uc',
  `label` VARCHAR(50) DEFAULT '',
  `url` TEXT NOT NULL,
  `password` VARCHAR(50) DEFAULT '',
  `sort_order` INT DEFAULT 0,
  `is_active` TINYINT(1) DEFAULT 1,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  KEY `idx_app` (`app_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `clicks` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `link_id` INT UNSIGNED NOT NULL,
  `ip` VARCHAR(64) DEFAULT '',
  `user_agent` VARCHAR(255) DEFAULT '',
  `referer` VARCHAR(255) DEFAULT '',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  KEY `idx_link_time` (`link_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `settings` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `key` VARCHAR(64) NOT NULL UNIQUE,
  `value` TEXT,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `banners` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `image` VARCHAR(500) NOT NULL,
  `title` VARCHAR(100) DEFAULT '',
  `app_id` INT DEFAULT NULL,
  `url` VARCHAR(500) DEFAULT '',
  `sort_order` INT DEFAULT 0,
  `is_active` TINYINT DEFAULT 1,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `crash_reports` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `device` VARCHAR(100) DEFAULT '',
  `android_version` VARCHAR(30) DEFAULT '',
  `app_version` VARCHAR(30) DEFAULT '',
  `stack` TEXT,
  `ip` VARCHAR(45) DEFAULT '',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `harm_reports` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `app_id` INT UNSIGNED DEFAULT 0,
  `app_name` VARCHAR(100) DEFAULT '',
  `content` TEXT,
  `contact` VARCHAR(100) DEFAULT '',
  `status` TINYINT DEFAULT 0,
  `ip` VARCHAR(45) DEFAULT '',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `sessions` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `user_id` INT UNSIGNED NOT NULL,
  `token` VARCHAR(64) NOT NULL,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  KEY `idx_token` (`token`),
  KEY `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `ws_client_msgs` (
  `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `user_id` INT UNSIGNED NOT NULL,
  `client_msg_id` VARCHAR(64) NOT NULL,
  `msg_id` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `conv_id` INT UNSIGNED NOT NULL DEFAULT 0,
  `group_id` INT UNSIGNED NOT NULL DEFAULT 0,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_user_client` (`user_id`, `client_msg_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `contributors` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `qq` VARCHAR(20) NOT NULL DEFAULT '',
  `name` VARCHAR(50) NOT NULL DEFAULT '',
  `bio` VARCHAR(255) NOT NULL DEFAULT '',
  `sort_order` INT NOT NULL DEFAULT 0,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_qq` (`qq`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `player_cache` (
  `qiu_id` VARCHAR(40) NOT NULL COMMENT '球球号',
  `username` VARCHAR(80) NOT NULL DEFAULT '' COMMENT '游戏昵称',
  `avatar` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像 URL',
  `rank_no` BIGINT NOT NULL DEFAULT 0 COMMENT '排名',
  `rank_text` VARCHAR(60) NOT NULL DEFAULT '' COMMENT '排名文字(如 1324171794)',
  `level` VARCHAR(60) NOT NULL DEFAULT '' COMMENT '当前段位',
  `max_level` VARCHAR(60) NOT NULL DEFAULT '' COMMENT '最高段位',
  `record_json` MEDIUMTEXT NULL COMMENT '战绩(JSON)',
  `raw_json` MEDIUMTEXT NULL COMMENT '上游原始返回(JSON)',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`qiu_id`),
  KEY `idx_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `email_codes` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `email` VARCHAR(120) NOT NULL,
  `code` VARCHAR(10) NOT NULL,
  `purpose` VARCHAR(20) NOT NULL DEFAULT 'register',
  `tries` INT NOT NULL DEFAULT 0,
  `used` TINYINT(1) NOT NULL DEFAULT 0,
  `ip` VARCHAR(64) DEFAULT '',
  `expires_at` DATETIME NOT NULL,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  KEY `idx_email_purpose` (`email`, `purpose`),
  KEY `idx_ip_created` (`ip`, `created_at`),
  KEY `idx_expires` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='邮箱验证码';

CREATE TABLE IF NOT EXISTS `social_groups` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `name` VARCHAR(50) NOT NULL UNIQUE,
  `icon` VARCHAR(255) DEFAULT '',
  `description` VARCHAR(255) DEFAULT '',
  `notice` TEXT,
  `sort_order` INT DEFAULT 0,
  `is_active` TINYINT(1) DEFAULT 1,
  `all_muted` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '1=开启全体禁言(仅管理员可发言)',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `social_messages` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `group_id` INT UNSIGNED NOT NULL,
  `user_id` INT UNSIGNED NOT NULL,
  `content` TEXT,
  `at_users` VARCHAR(255) DEFAULT '',
  `quote_id` INT NOT NULL DEFAULT 0 COMMENT '被引用的消息 id, 0=不是引用',
  `image` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '图片地址(对象存储)',
  `image_w` INT UNSIGNED NOT NULL DEFAULT 0,
  `image_h` INT UNSIGNED NOT NULL DEFAULT 0,
  `video` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '视频URL',
  `video_w` INT UNSIGNED NOT NULL DEFAULT 0,
  `video_h` INT UNSIGNED NOT NULL DEFAULT 0,
  `video_duration` INT NOT NULL DEFAULT 0 COMMENT '视频时长(秒)',
  `video_size` BIGINT NOT NULL DEFAULT 0 COMMENT '视频字节数',
  `msg_type` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '空/text=普通, system=系统, video=视频',
  `is_recalled` TINYINT(1) DEFAULT 0,
  `recalled_by` INT UNSIGNED DEFAULT 0,
  `recalled_at` DATETIME DEFAULT NULL,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  KEY `idx_group_msg` (`group_id`, `id`),
  KEY `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `notifications` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `user_id` INT UNSIGNED NOT NULL,
  `title` VARCHAR(100) DEFAULT '',
  `content` TEXT,
  `type` VARCHAR(20) DEFAULT 'system',
  `link` VARCHAR(500) DEFAULT '',
  `is_read` TINYINT(1) DEFAULT 0,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  KEY `idx_user_read` (`user_id`, `is_read`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `captcha_codes` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `token` VARCHAR(64) NOT NULL UNIQUE,
  `code` VARCHAR(10) NOT NULL,
  `ip` VARCHAR(45) DEFAULT '',
  `used` TINYINT(1) DEFAULT 0,
  `expires_at` DATETIME NOT NULL,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `social_group_members` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `group_id` INT UNSIGNED NOT NULL,
  `user_id` INT UNSIGNED NOT NULL,
  `role` VARCHAR(16) NOT NULL DEFAULT 'member' COMMENT 'owner/admin/member',
  `joined_at` DATETIME NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_group_user` (`group_id`, `user_id`),
  KEY `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `social_mutes` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT,
  `group_id` INT UNSIGNED NOT NULL,
  `user_id` INT UNSIGNED NOT NULL,
  `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_group_user` (`group_id`, `user_id`),
  KEY `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `social_reads` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` INT UNSIGNED NOT NULL,
  `group_id` INT UNSIGNED NOT NULL,
  `last_read_id` INT UNSIGNED NOT NULL DEFAULT 0,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_group` (`user_id`, `group_id`),
  KEY `idx_group` (`group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `social_user_mutes` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `group_id` INT NOT NULL DEFAULT 0 COMMENT '0 = 全站禁言',
  `user_id` INT NOT NULL,
  `until_at` DATETIME NULL COMMENT 'NULL = 永久',
  `reason` VARCHAR(120) NOT NULL DEFAULT '',
  `created_by` INT NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_group_user` (`group_id`, `user_id`),
  KEY `idx_user` (`user_id`),
  KEY `idx_until` (`until_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `social_pms` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `user_a` INT UNSIGNED NOT NULL,
  `user_b` INT UNSIGNED NOT NULL,
  `last_message_id` BIGINT UNSIGNED DEFAULT 0,
  `last_at` DATETIME DEFAULT NULL,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_pair` (`user_a`, `user_b`),
  KEY `idx_b` (`user_b`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `social_pm_messages` (
  `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `conv_id` INT UNSIGNED NOT NULL,
  `from_user` INT UNSIGNED NOT NULL,
  `to_user` INT UNSIGNED NOT NULL,
  `content` TEXT,
  `image` VARCHAR(255) DEFAULT '',
  `image_w` INT UNSIGNED DEFAULT 0,
  `image_h` INT UNSIGNED DEFAULT 0,
  `video` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '视频URL',
  `video_w` INT UNSIGNED NOT NULL DEFAULT 0,
  `video_h` INT UNSIGNED NOT NULL DEFAULT 0,
  `video_duration` INT NOT NULL DEFAULT 0 COMMENT '视频时长(秒)',
  `video_size` BIGINT NOT NULL DEFAULT 0 COMMENT '视频字节数',
  `msg_type` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '消息类型: video=视频',
  `is_recalled` TINYINT(1) DEFAULT 0,
  `recalled_by` INT UNSIGNED DEFAULT 0,
  `recalled_at` DATETIME DEFAULT NULL,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  KEY `idx_conv` (`conv_id`, `id`),
  KEY `idx_to` (`to_user`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `social_pm_reads` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `user_id` INT UNSIGNED NOT NULL,
  `conv_id` INT UNSIGNED NOT NULL,
  `last_read_id` BIGINT UNSIGNED DEFAULT 0,
  `updated_at` DATETIME DEFAULT NULL,
  UNIQUE KEY `uk_user_conv` (`user_id`, `conv_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `lottery_prizes` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `name` VARCHAR(50) NOT NULL,
  `card_type` VARCHAR(20) NOT NULL DEFAULT '通用',
  `description` VARCHAR(255) DEFAULT '',
  `sort_order` INT DEFAULT 0,
  `is_active` TINYINT(1) DEFAULT 1,
  `weight` INT NOT NULL DEFAULT 100 COMMENT '抽奖权重, 越大越容易抽到, 0=不参与',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `lottery_codes` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `prize_id` INT UNSIGNED NOT NULL,
  `code` VARCHAR(64) NOT NULL,
  `user_id` INT UNSIGNED DEFAULT 0,
  `used_at` DATETIME DEFAULT NULL,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_prize_used` (`prize_id`, `user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `lottery_draws` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `user_id` INT UNSIGNED NOT NULL,
  `prize_id` INT UNSIGNED NOT NULL,
  `code_id` INT UNSIGNED DEFAULT 0,
  `code` VARCHAR(64) NOT NULL,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  KEY `idx_user` (`user_id`),
  KEY `idx_prize` (`prize_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT IGNORE INTO `settings` (`key`, `value`) VALUES
('latest_version', '{"version":"1.0.0","url":"","update_log":""}'),
('user_tag_presets', '["官方","已核实","骗子","风险用户"]'),
('video_config', '{"enabled":1,"max_mb":100,"total_limit_mb":600,"keep_days":0,"auto_clean":1}'),
('lottery_config', '{"enabled":0,"title":"免费抽卡密","content":"关注风铃分享库, 天天有机会抽到天卡 / 周卡 / 月卡卡密！\\n抽到的卡密会同时保存在「我的 → 消息中心」, 可随时查看复制。","success_text":"","empty_text":"奖品已抽完, 请稍后再来","per_user_limit":1,"daily_limit":0,"week_limit":0,"daily_reset_time":"00:00","cooldown_seconds":0,"daily_total_limit":0,"windows_enabled":0,"windows":[],"start_date":"","end_date":"","show_prizes":1,"show_stock":1,"notify_winner":1}');
