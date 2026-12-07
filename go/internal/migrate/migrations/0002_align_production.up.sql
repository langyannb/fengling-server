-- 0002_align_production.up.sql — make an existing installation reach the 0001 baseline.
--
-- Additive only: every statement is CREATE TABLE IF NOT EXISTS / ALTER .. ADD .. IF NOT EXISTS,
-- so it is safe to run more than once and never drops or rewrites existing rows.
--
-- The before/after snapshots plus `_schema_align_journal` record exactly which objects this
-- run created, so 0002_align_production.down.sql can remove exactly those and nothing that
-- already existed. On a database that already has every baseline object only genuinely
-- missing objects are journaled (production records just users.idx_role_active).
--
-- Requires MariaDB 10.6+ (the ADD COLUMN/INDEX IF NOT EXISTS syntax is MariaDB-only).
--
-- Known residuals this file does NOT touch, because they are pre-existing columns rather
-- than missing objects: users.role DEFAULT 'admin' on pre-2025 installs, index names
-- (`username` vs `uk_username`, `token` vs `idx_token`), NULL/COMMENT drift. See
-- deploy/RUNBOOK-go-cutover.md §Schema precheck.

CREATE TABLE IF NOT EXISTS `_schema_align_journal` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `migration` VARCHAR(64) NOT NULL,
  `kind` VARCHAR(8) NOT NULL,
  `object_name` VARCHAR(255) NOT NULL,
  `undo` TEXT NOT NULL,
  `applied_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_journal` (`migration`,`kind`,`object_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

DROP TABLE IF EXISTS `_schema_align_0002_before`;
CREATE TABLE `_schema_align_0002_before` (`kind` VARCHAR(8) NOT NULL, `object_name` VARCHAR(255) NOT NULL, KEY `k` (`kind`,`object_name`)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
INSERT INTO `_schema_align_0002_before` (`kind`,`object_name`)
SELECT 'table', table_name FROM information_schema.tables
 WHERE table_schema = DATABASE() AND table_type = 'BASE TABLE'
   AND LEFT(table_name,13) <> '_schema_align'
UNION ALL
SELECT 'column', CONCAT(table_name,'.',column_name) FROM information_schema.columns
 WHERE table_schema = DATABASE() AND LEFT(table_name,13) <> '_schema_align'
UNION ALL
SELECT DISTINCT 'index', CONCAT(table_name,'.',index_name) FROM information_schema.statistics
 WHERE table_schema = DATABASE() AND LEFT(table_name,13) <> '_schema_align';

-- 1. Tables the baseline expects.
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

-- 2. Columns the baseline expects on tables that already exist.
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `username` VARCHAR(50) NOT NULL;
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `password` VARCHAR(255) NOT NULL;
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `nickname` VARCHAR(50) DEFAULT '';
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `email` VARCHAR(120) NULL DEFAULT NULL COMMENT '邮箱';
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `email_verified` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '邮箱已验证';
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `avatar` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像URL';
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `bio` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '简介';
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `role` VARCHAR(20) NOT NULL DEFAULT 'user' COMMENT '角色 user/admin';
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `token` VARCHAR(64) DEFAULT NULL;
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `is_active` TINYINT(1) DEFAULT 1;
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `tags` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '管理员自定义标签, 逗号分隔';
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `lottery_quota` INT NOT NULL DEFAULT -1 COMMENT '单独抽奖次数, -1=跟随活动默认';
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `lottery_reset_at` DATETIME DEFAULT NULL COMMENT '抽奖次数重置时间, 计数只看此时间之后';
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `lottery_day_reset_at` DATETIME NULL COMMENT '当天抽奖计数清零时间, 之前的记录不算今天的次数';
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `last_login_at` TIMESTAMP NULL DEFAULT NULL COMMENT '最后登录';
ALTER TABLE `users` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `categories` ADD COLUMN IF NOT EXISTS `parent_id` INT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE `categories` ADD COLUMN IF NOT EXISTS `name` VARCHAR(50) NOT NULL UNIQUE;
ALTER TABLE `categories` ADD COLUMN IF NOT EXISTS `color` VARCHAR(20) DEFAULT '#4C6FFF';
ALTER TABLE `categories` ADD COLUMN IF NOT EXISTS `icon` VARCHAR(255) DEFAULT '';
ALTER TABLE `categories` ADD COLUMN IF NOT EXISTS `sort_order` INT DEFAULT 0;
ALTER TABLE `categories` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `category_id` INT UNSIGNED DEFAULT NULL;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `name` VARCHAR(100) NOT NULL;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `icon` VARCHAR(255) DEFAULT '';
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `version` VARCHAR(50) DEFAULT '';
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `release_date` DATE DEFAULT NULL;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `is_new` TINYINT DEFAULT 0;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `new_until` DATETIME DEFAULT NULL COMMENT '「新」标到期时间, NULL=无标';
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `description` TEXT;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `screenshots` TEXT DEFAULT NULL COMMENT '介绍图片 JSON 数组';
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `contributor_qq` VARCHAR(20) DEFAULT '';
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `package_name` VARCHAR(100) DEFAULT '';
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `download_count` INT UNSIGNED DEFAULT 0;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `rating` DECIMAL(2,1) DEFAULT 0.0;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `sort_order` INT DEFAULT 0;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `pack_id` INT DEFAULT NULL COMMENT '指向父整合包, NULL=独立软件';
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `is_top` TINYINT DEFAULT 0;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `is_featured` TINYINT DEFAULT 0;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `is_active` TINYINT(1) DEFAULT 1;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE `apps` ADD COLUMN IF NOT EXISTS `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;

ALTER TABLE `pan_links` ADD COLUMN IF NOT EXISTS `app_id` INT UNSIGNED NOT NULL;
ALTER TABLE `pan_links` ADD COLUMN IF NOT EXISTS `pan_type` VARCHAR(20) DEFAULT 'uc';
ALTER TABLE `pan_links` ADD COLUMN IF NOT EXISTS `label` VARCHAR(50) DEFAULT '';
ALTER TABLE `pan_links` ADD COLUMN IF NOT EXISTS `url` TEXT NOT NULL;
ALTER TABLE `pan_links` ADD COLUMN IF NOT EXISTS `password` VARCHAR(50) DEFAULT '';
ALTER TABLE `pan_links` ADD COLUMN IF NOT EXISTS `sort_order` INT DEFAULT 0;
ALTER TABLE `pan_links` ADD COLUMN IF NOT EXISTS `is_active` TINYINT(1) DEFAULT 1;
ALTER TABLE `pan_links` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `clicks` ADD COLUMN IF NOT EXISTS `link_id` INT UNSIGNED NOT NULL;
ALTER TABLE `clicks` ADD COLUMN IF NOT EXISTS `ip` VARCHAR(64) DEFAULT '';
ALTER TABLE `clicks` ADD COLUMN IF NOT EXISTS `user_agent` VARCHAR(255) DEFAULT '';
ALTER TABLE `clicks` ADD COLUMN IF NOT EXISTS `referer` VARCHAR(255) DEFAULT '';
ALTER TABLE `clicks` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `settings` ADD COLUMN IF NOT EXISTS `key` VARCHAR(64) NOT NULL UNIQUE;
ALTER TABLE `settings` ADD COLUMN IF NOT EXISTS `value` TEXT;
ALTER TABLE `settings` ADD COLUMN IF NOT EXISTS `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;

ALTER TABLE `banners` ADD COLUMN IF NOT EXISTS `image` VARCHAR(500) NOT NULL;
ALTER TABLE `banners` ADD COLUMN IF NOT EXISTS `title` VARCHAR(100) DEFAULT '';
ALTER TABLE `banners` ADD COLUMN IF NOT EXISTS `app_id` INT DEFAULT NULL;
ALTER TABLE `banners` ADD COLUMN IF NOT EXISTS `url` VARCHAR(500) DEFAULT '';
ALTER TABLE `banners` ADD COLUMN IF NOT EXISTS `sort_order` INT DEFAULT 0;
ALTER TABLE `banners` ADD COLUMN IF NOT EXISTS `is_active` TINYINT DEFAULT 1;
ALTER TABLE `banners` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `crash_reports` ADD COLUMN IF NOT EXISTS `device` VARCHAR(100) DEFAULT '';
ALTER TABLE `crash_reports` ADD COLUMN IF NOT EXISTS `android_version` VARCHAR(30) DEFAULT '';
ALTER TABLE `crash_reports` ADD COLUMN IF NOT EXISTS `app_version` VARCHAR(30) DEFAULT '';
ALTER TABLE `crash_reports` ADD COLUMN IF NOT EXISTS `stack` TEXT;
ALTER TABLE `crash_reports` ADD COLUMN IF NOT EXISTS `ip` VARCHAR(45) DEFAULT '';
ALTER TABLE `crash_reports` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `harm_reports` ADD COLUMN IF NOT EXISTS `app_id` INT UNSIGNED DEFAULT 0;
ALTER TABLE `harm_reports` ADD COLUMN IF NOT EXISTS `app_name` VARCHAR(100) DEFAULT '';
ALTER TABLE `harm_reports` ADD COLUMN IF NOT EXISTS `content` TEXT;
ALTER TABLE `harm_reports` ADD COLUMN IF NOT EXISTS `contact` VARCHAR(100) DEFAULT '';
ALTER TABLE `harm_reports` ADD COLUMN IF NOT EXISTS `status` TINYINT DEFAULT 0;
ALTER TABLE `harm_reports` ADD COLUMN IF NOT EXISTS `ip` VARCHAR(45) DEFAULT '';
ALTER TABLE `harm_reports` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `sessions` ADD COLUMN IF NOT EXISTS `user_id` INT UNSIGNED NOT NULL;
ALTER TABLE `sessions` ADD COLUMN IF NOT EXISTS `token` VARCHAR(64) NOT NULL;
ALTER TABLE `sessions` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `ws_client_msgs` ADD COLUMN IF NOT EXISTS `user_id` INT UNSIGNED NOT NULL;
ALTER TABLE `ws_client_msgs` ADD COLUMN IF NOT EXISTS `client_msg_id` VARCHAR(64) NOT NULL;
ALTER TABLE `ws_client_msgs` ADD COLUMN IF NOT EXISTS `msg_id` BIGINT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE `ws_client_msgs` ADD COLUMN IF NOT EXISTS `conv_id` INT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE `ws_client_msgs` ADD COLUMN IF NOT EXISTS `group_id` INT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE `ws_client_msgs` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `contributors` ADD COLUMN IF NOT EXISTS `qq` VARCHAR(20) NOT NULL DEFAULT '';
ALTER TABLE `contributors` ADD COLUMN IF NOT EXISTS `name` VARCHAR(50) NOT NULL DEFAULT '';
ALTER TABLE `contributors` ADD COLUMN IF NOT EXISTS `bio` VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE `contributors` ADD COLUMN IF NOT EXISTS `sort_order` INT NOT NULL DEFAULT 0;
ALTER TABLE `contributors` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `player_cache` ADD COLUMN IF NOT EXISTS `qiu_id` VARCHAR(40) NOT NULL COMMENT '球球号';
ALTER TABLE `player_cache` ADD COLUMN IF NOT EXISTS `username` VARCHAR(80) NOT NULL DEFAULT '' COMMENT '游戏昵称';
ALTER TABLE `player_cache` ADD COLUMN IF NOT EXISTS `avatar` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像 URL';
ALTER TABLE `player_cache` ADD COLUMN IF NOT EXISTS `rank_no` BIGINT NOT NULL DEFAULT 0 COMMENT '排名';
ALTER TABLE `player_cache` ADD COLUMN IF NOT EXISTS `rank_text` VARCHAR(60) NOT NULL DEFAULT '' COMMENT '排名文字(如 1324171794)';
ALTER TABLE `player_cache` ADD COLUMN IF NOT EXISTS `level` VARCHAR(60) NOT NULL DEFAULT '' COMMENT '当前段位';
ALTER TABLE `player_cache` ADD COLUMN IF NOT EXISTS `max_level` VARCHAR(60) NOT NULL DEFAULT '' COMMENT '最高段位';
ALTER TABLE `player_cache` ADD COLUMN IF NOT EXISTS `record_json` MEDIUMTEXT NULL COMMENT '战绩(JSON)';
ALTER TABLE `player_cache` ADD COLUMN IF NOT EXISTS `raw_json` MEDIUMTEXT NULL COMMENT '上游原始返回(JSON)';
ALTER TABLE `player_cache` ADD COLUMN IF NOT EXISTS `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `email_codes` ADD COLUMN IF NOT EXISTS `email` VARCHAR(120) NOT NULL;
ALTER TABLE `email_codes` ADD COLUMN IF NOT EXISTS `code` VARCHAR(10) NOT NULL;
ALTER TABLE `email_codes` ADD COLUMN IF NOT EXISTS `purpose` VARCHAR(20) NOT NULL DEFAULT 'register';
ALTER TABLE `email_codes` ADD COLUMN IF NOT EXISTS `tries` INT NOT NULL DEFAULT 0;
ALTER TABLE `email_codes` ADD COLUMN IF NOT EXISTS `used` TINYINT(1) NOT NULL DEFAULT 0;
ALTER TABLE `email_codes` ADD COLUMN IF NOT EXISTS `ip` VARCHAR(64) DEFAULT '';
ALTER TABLE `email_codes` ADD COLUMN IF NOT EXISTS `expires_at` DATETIME NOT NULL;
ALTER TABLE `email_codes` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `social_groups` ADD COLUMN IF NOT EXISTS `name` VARCHAR(50) NOT NULL UNIQUE;
ALTER TABLE `social_groups` ADD COLUMN IF NOT EXISTS `icon` VARCHAR(255) DEFAULT '';
ALTER TABLE `social_groups` ADD COLUMN IF NOT EXISTS `description` VARCHAR(255) DEFAULT '';
ALTER TABLE `social_groups` ADD COLUMN IF NOT EXISTS `notice` TEXT;
ALTER TABLE `social_groups` ADD COLUMN IF NOT EXISTS `sort_order` INT DEFAULT 0;
ALTER TABLE `social_groups` ADD COLUMN IF NOT EXISTS `is_active` TINYINT(1) DEFAULT 1;
ALTER TABLE `social_groups` ADD COLUMN IF NOT EXISTS `all_muted` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '1=开启全体禁言(仅管理员可发言)';
ALTER TABLE `social_groups` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `group_id` INT UNSIGNED NOT NULL;
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `user_id` INT UNSIGNED NOT NULL;
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `content` TEXT;
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `at_users` VARCHAR(255) DEFAULT '';
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `quote_id` INT NOT NULL DEFAULT 0 COMMENT '被引用的消息 id, 0=不是引用';
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `image` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '图片地址(对象存储)';
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `image_w` INT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `image_h` INT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `video` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '视频URL';
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `video_w` INT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `video_h` INT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `video_duration` INT NOT NULL DEFAULT 0 COMMENT '视频时长(秒)';
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `video_size` BIGINT NOT NULL DEFAULT 0 COMMENT '视频字节数';
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `msg_type` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '空/text=普通, system=系统, video=视频';
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `is_recalled` TINYINT(1) DEFAULT 0;
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `recalled_by` INT UNSIGNED DEFAULT 0;
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `recalled_at` DATETIME DEFAULT NULL;
ALTER TABLE `social_messages` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `notifications` ADD COLUMN IF NOT EXISTS `user_id` INT UNSIGNED NOT NULL;
ALTER TABLE `notifications` ADD COLUMN IF NOT EXISTS `title` VARCHAR(100) DEFAULT '';
ALTER TABLE `notifications` ADD COLUMN IF NOT EXISTS `content` TEXT;
ALTER TABLE `notifications` ADD COLUMN IF NOT EXISTS `type` VARCHAR(20) DEFAULT 'system';
ALTER TABLE `notifications` ADD COLUMN IF NOT EXISTS `link` VARCHAR(500) DEFAULT '';
ALTER TABLE `notifications` ADD COLUMN IF NOT EXISTS `is_read` TINYINT(1) DEFAULT 0;
ALTER TABLE `notifications` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `captcha_codes` ADD COLUMN IF NOT EXISTS `token` VARCHAR(64) NOT NULL UNIQUE;
ALTER TABLE `captcha_codes` ADD COLUMN IF NOT EXISTS `code` VARCHAR(10) NOT NULL;
ALTER TABLE `captcha_codes` ADD COLUMN IF NOT EXISTS `ip` VARCHAR(45) DEFAULT '';
ALTER TABLE `captcha_codes` ADD COLUMN IF NOT EXISTS `used` TINYINT(1) DEFAULT 0;
ALTER TABLE `captcha_codes` ADD COLUMN IF NOT EXISTS `expires_at` DATETIME NOT NULL;
ALTER TABLE `captcha_codes` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `social_group_members` ADD COLUMN IF NOT EXISTS `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT;
ALTER TABLE `social_group_members` ADD COLUMN IF NOT EXISTS `group_id` INT UNSIGNED NOT NULL;
ALTER TABLE `social_group_members` ADD COLUMN IF NOT EXISTS `user_id` INT UNSIGNED NOT NULL;
ALTER TABLE `social_group_members` ADD COLUMN IF NOT EXISTS `role` VARCHAR(16) NOT NULL DEFAULT 'member' COMMENT 'owner/admin/member';
ALTER TABLE `social_group_members` ADD COLUMN IF NOT EXISTS `joined_at` DATETIME NOT NULL;

ALTER TABLE `social_mutes` ADD COLUMN IF NOT EXISTS `id` INT UNSIGNED NOT NULL AUTO_INCREMENT;
ALTER TABLE `social_mutes` ADD COLUMN IF NOT EXISTS `group_id` INT UNSIGNED NOT NULL;
ALTER TABLE `social_mutes` ADD COLUMN IF NOT EXISTS `user_id` INT UNSIGNED NOT NULL;
ALTER TABLE `social_mutes` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `social_reads` ADD COLUMN IF NOT EXISTS `id` INT UNSIGNED NOT NULL AUTO_INCREMENT;
ALTER TABLE `social_reads` ADD COLUMN IF NOT EXISTS `user_id` INT UNSIGNED NOT NULL;
ALTER TABLE `social_reads` ADD COLUMN IF NOT EXISTS `group_id` INT UNSIGNED NOT NULL;
ALTER TABLE `social_reads` ADD COLUMN IF NOT EXISTS `last_read_id` INT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE `social_reads` ADD COLUMN IF NOT EXISTS `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `social_user_mutes` ADD COLUMN IF NOT EXISTS `group_id` INT NOT NULL DEFAULT 0 COMMENT '0 = 全站禁言';
ALTER TABLE `social_user_mutes` ADD COLUMN IF NOT EXISTS `user_id` INT NOT NULL;
ALTER TABLE `social_user_mutes` ADD COLUMN IF NOT EXISTS `until_at` DATETIME NULL COMMENT 'NULL = 永久';
ALTER TABLE `social_user_mutes` ADD COLUMN IF NOT EXISTS `reason` VARCHAR(120) NOT NULL DEFAULT '';
ALTER TABLE `social_user_mutes` ADD COLUMN IF NOT EXISTS `created_by` INT NOT NULL DEFAULT 0;
ALTER TABLE `social_user_mutes` ADD COLUMN IF NOT EXISTS `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `social_pms` ADD COLUMN IF NOT EXISTS `user_a` INT UNSIGNED NOT NULL;
ALTER TABLE `social_pms` ADD COLUMN IF NOT EXISTS `user_b` INT UNSIGNED NOT NULL;
ALTER TABLE `social_pms` ADD COLUMN IF NOT EXISTS `last_message_id` BIGINT UNSIGNED DEFAULT 0;
ALTER TABLE `social_pms` ADD COLUMN IF NOT EXISTS `last_at` DATETIME DEFAULT NULL;
ALTER TABLE `social_pms` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `conv_id` INT UNSIGNED NOT NULL;
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `from_user` INT UNSIGNED NOT NULL;
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `to_user` INT UNSIGNED NOT NULL;
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `content` TEXT;
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `image` VARCHAR(255) DEFAULT '';
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `image_w` INT UNSIGNED DEFAULT 0;
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `image_h` INT UNSIGNED DEFAULT 0;
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `video` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '视频URL';
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `video_w` INT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `video_h` INT UNSIGNED NOT NULL DEFAULT 0;
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `video_duration` INT NOT NULL DEFAULT 0 COMMENT '视频时长(秒)';
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `video_size` BIGINT NOT NULL DEFAULT 0 COMMENT '视频字节数';
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `msg_type` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '消息类型: video=视频';
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `is_recalled` TINYINT(1) DEFAULT 0;
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `recalled_by` INT UNSIGNED DEFAULT 0;
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `recalled_at` DATETIME DEFAULT NULL;
ALTER TABLE `social_pm_messages` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `social_pm_reads` ADD COLUMN IF NOT EXISTS `user_id` INT UNSIGNED NOT NULL;
ALTER TABLE `social_pm_reads` ADD COLUMN IF NOT EXISTS `conv_id` INT UNSIGNED NOT NULL;
ALTER TABLE `social_pm_reads` ADD COLUMN IF NOT EXISTS `last_read_id` BIGINT UNSIGNED DEFAULT 0;
ALTER TABLE `social_pm_reads` ADD COLUMN IF NOT EXISTS `updated_at` DATETIME DEFAULT NULL;

ALTER TABLE `lottery_prizes` ADD COLUMN IF NOT EXISTS `name` VARCHAR(50) NOT NULL;
ALTER TABLE `lottery_prizes` ADD COLUMN IF NOT EXISTS `card_type` VARCHAR(20) NOT NULL DEFAULT '通用';
ALTER TABLE `lottery_prizes` ADD COLUMN IF NOT EXISTS `description` VARCHAR(255) DEFAULT '';
ALTER TABLE `lottery_prizes` ADD COLUMN IF NOT EXISTS `sort_order` INT DEFAULT 0;
ALTER TABLE `lottery_prizes` ADD COLUMN IF NOT EXISTS `is_active` TINYINT(1) DEFAULT 1;
ALTER TABLE `lottery_prizes` ADD COLUMN IF NOT EXISTS `weight` INT NOT NULL DEFAULT 100 COMMENT '抽奖权重, 越大越容易抽到, 0=不参与';
ALTER TABLE `lottery_prizes` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `lottery_codes` ADD COLUMN IF NOT EXISTS `prize_id` INT UNSIGNED NOT NULL;
ALTER TABLE `lottery_codes` ADD COLUMN IF NOT EXISTS `code` VARCHAR(64) NOT NULL;
ALTER TABLE `lottery_codes` ADD COLUMN IF NOT EXISTS `user_id` INT UNSIGNED DEFAULT 0;
ALTER TABLE `lottery_codes` ADD COLUMN IF NOT EXISTS `used_at` DATETIME DEFAULT NULL;
ALTER TABLE `lottery_codes` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE `lottery_draws` ADD COLUMN IF NOT EXISTS `user_id` INT UNSIGNED NOT NULL;
ALTER TABLE `lottery_draws` ADD COLUMN IF NOT EXISTS `prize_id` INT UNSIGNED NOT NULL;
ALTER TABLE `lottery_draws` ADD COLUMN IF NOT EXISTS `code_id` INT UNSIGNED DEFAULT 0;
ALTER TABLE `lottery_draws` ADD COLUMN IF NOT EXISTS `code` VARCHAR(64) NOT NULL;
ALTER TABLE `lottery_draws` ADD COLUMN IF NOT EXISTS `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

-- 3. Indexes the baseline expects.
--    contributors.uk_qq / sessions.idx_token are intentionally skipped: production already
--    has the same columns uniquely indexed under the names `qq` / `token` (strictly stronger),
--    so a second index would only add write cost.
ALTER TABLE `users` ADD UNIQUE KEY IF NOT EXISTS `uk_username` (`username`);
ALTER TABLE `users` ADD UNIQUE KEY IF NOT EXISTS `uk_email` (`email`);
ALTER TABLE `users` ADD KEY IF NOT EXISTS `idx_role_active` (`role`, `is_active`);

ALTER TABLE `categories` ADD KEY IF NOT EXISTS `idx_parent` (`parent_id`);

ALTER TABLE `apps` ADD KEY IF NOT EXISTS `idx_category` (`category_id`);
ALTER TABLE `apps` ADD KEY IF NOT EXISTS `idx_active` (`is_active`);

ALTER TABLE `pan_links` ADD KEY IF NOT EXISTS `idx_app` (`app_id`);

ALTER TABLE `clicks` ADD KEY IF NOT EXISTS `idx_link_time` (`link_id`, `created_at`);





ALTER TABLE `sessions` ADD KEY IF NOT EXISTS `idx_user` (`user_id`);

ALTER TABLE `ws_client_msgs` ADD UNIQUE KEY IF NOT EXISTS `uk_user_client` (`user_id`, `client_msg_id`);


ALTER TABLE `player_cache` ADD KEY IF NOT EXISTS `idx_username` (`username`);

ALTER TABLE `email_codes` ADD KEY IF NOT EXISTS `idx_email_purpose` (`email`, `purpose`);
ALTER TABLE `email_codes` ADD KEY IF NOT EXISTS `idx_ip_created` (`ip`, `created_at`);
ALTER TABLE `email_codes` ADD KEY IF NOT EXISTS `idx_expires` (`expires_at`);


ALTER TABLE `social_messages` ADD KEY IF NOT EXISTS `idx_group_msg` (`group_id`, `id`);
ALTER TABLE `social_messages` ADD KEY IF NOT EXISTS `idx_user` (`user_id`);

ALTER TABLE `notifications` ADD KEY IF NOT EXISTS `idx_user_read` (`user_id`, `is_read`);


ALTER TABLE `social_group_members` ADD UNIQUE KEY IF NOT EXISTS `uk_group_user` (`group_id`, `user_id`);
ALTER TABLE `social_group_members` ADD KEY IF NOT EXISTS `idx_user` (`user_id`);

ALTER TABLE `social_mutes` ADD UNIQUE KEY IF NOT EXISTS `uk_group_user` (`group_id`, `user_id`);
ALTER TABLE `social_mutes` ADD KEY IF NOT EXISTS `idx_user` (`user_id`);

ALTER TABLE `social_reads` ADD UNIQUE KEY IF NOT EXISTS `uk_user_group` (`user_id`, `group_id`);
ALTER TABLE `social_reads` ADD KEY IF NOT EXISTS `idx_group` (`group_id`);

ALTER TABLE `social_user_mutes` ADD UNIQUE KEY IF NOT EXISTS `uk_group_user` (`group_id`, `user_id`);
ALTER TABLE `social_user_mutes` ADD KEY IF NOT EXISTS `idx_user` (`user_id`);
ALTER TABLE `social_user_mutes` ADD KEY IF NOT EXISTS `idx_until` (`until_at`);

ALTER TABLE `social_pms` ADD UNIQUE KEY IF NOT EXISTS `uk_pair` (`user_a`, `user_b`);
ALTER TABLE `social_pms` ADD KEY IF NOT EXISTS `idx_b` (`user_b`);

ALTER TABLE `social_pm_messages` ADD KEY IF NOT EXISTS `idx_conv` (`conv_id`, `id`);
ALTER TABLE `social_pm_messages` ADD KEY IF NOT EXISTS `idx_to` (`to_user`, `id`);

ALTER TABLE `social_pm_reads` ADD UNIQUE KEY IF NOT EXISTS `uk_user_conv` (`user_id`, `conv_id`);

ALTER TABLE `lottery_prizes` ADD UNIQUE KEY IF NOT EXISTS `uk_name` (`name`);

ALTER TABLE `lottery_codes` ADD UNIQUE KEY IF NOT EXISTS `uk_code` (`code`);
ALTER TABLE `lottery_codes` ADD KEY IF NOT EXISTS `idx_prize_used` (`prize_id`, `user_id`);

ALTER TABLE `lottery_draws` ADD KEY IF NOT EXISTS `idx_user` (`user_id`);
ALTER TABLE `lottery_draws` ADD KEY IF NOT EXISTS `idx_prize` (`prize_id`);

DROP TABLE IF EXISTS `_schema_align_0002_after`;
CREATE TABLE `_schema_align_0002_after` (`kind` VARCHAR(8) NOT NULL, `object_name` VARCHAR(255) NOT NULL, KEY `k` (`kind`,`object_name`)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
INSERT INTO `_schema_align_0002_after` (`kind`,`object_name`)
SELECT 'table', table_name FROM information_schema.tables
 WHERE table_schema = DATABASE() AND table_type = 'BASE TABLE'
   AND LEFT(table_name,13) <> '_schema_align'
UNION ALL
SELECT 'column', CONCAT(table_name,'.',column_name) FROM information_schema.columns
 WHERE table_schema = DATABASE() AND LEFT(table_name,13) <> '_schema_align'
UNION ALL
SELECT DISTINCT 'index', CONCAT(table_name,'.',index_name) FROM information_schema.statistics
 WHERE table_schema = DATABASE() AND LEFT(table_name,13) <> '_schema_align';

-- 4. Journal what this run actually added (tables first, then columns, then indexes,
--    so the down file removes them in the reverse order).
INSERT INTO `_schema_align_journal` (`migration`,`kind`,`object_name`,`undo`)
SELECT '0002_align_production','table', a.object_name,
       CONCAT('DROP TABLE `', a.object_name, '`')
FROM `_schema_align_0002_after` a
LEFT JOIN `_schema_align_0002_before` b ON b.kind = a.kind AND b.object_name = a.object_name
WHERE a.kind = 'table' AND b.object_name IS NULL;

INSERT INTO `_schema_align_journal` (`migration`,`kind`,`object_name`,`undo`)
SELECT '0002_align_production','column', a.object_name,
       CONCAT('ALTER TABLE `', SUBSTRING_INDEX(a.object_name,'.',1),
              '` DROP COLUMN `', SUBSTRING_INDEX(a.object_name,'.',-1), '`')
FROM `_schema_align_0002_after` a
LEFT JOIN `_schema_align_0002_before` b ON b.kind = a.kind AND b.object_name = a.object_name
WHERE a.kind = 'column' AND b.object_name IS NULL
  AND SUBSTRING_INDEX(a.object_name,'.',1) IN
      (SELECT object_name FROM `_schema_align_0002_before` WHERE kind = 'table');

INSERT INTO `_schema_align_journal` (`migration`,`kind`,`object_name`,`undo`)
SELECT '0002_align_production','index', a.object_name,
       CONCAT('ALTER TABLE `', SUBSTRING_INDEX(a.object_name,'.',1),
              '` DROP INDEX `', SUBSTRING_INDEX(a.object_name,'.',-1), '`')
FROM `_schema_align_0002_after` a
LEFT JOIN `_schema_align_0002_before` b ON b.kind = a.kind AND b.object_name = a.object_name
WHERE a.kind = 'index' AND b.object_name IS NULL
  AND SUBSTRING_INDEX(a.object_name,'.',1) IN
      (SELECT object_name FROM `_schema_align_0002_before` WHERE kind = 'table');

DROP TABLE IF EXISTS `_schema_align_0002_after`;
DROP TABLE IF EXISTS `_schema_align_0002_before`;
