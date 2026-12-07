-- 风铃分享库 (flfxk) 数据库表结构
-- 用户表
CREATE TABLE IF NOT EXISTS `users` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `username` VARCHAR(50) NOT NULL UNIQUE,
  `password` VARCHAR(255) NOT NULL,
  `nickname` VARCHAR(50) DEFAULT '',
  `role` VARCHAR(20) DEFAULT 'admin',
  `token` VARCHAR(64) DEFAULT NULL,
  `is_active` TINYINT(1) DEFAULT 1,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 分类表 (parent_id=0 为顶级分类, 支持一级子分类树)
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

-- 软件表
CREATE TABLE IF NOT EXISTS `apps` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `category_id` INT UNSIGNED DEFAULT NULL,
  `name` VARCHAR(100) NOT NULL,
  `icon` VARCHAR(255) DEFAULT '',
  `version` VARCHAR(50) DEFAULT '',
  `description` TEXT,
  `package_name` VARCHAR(100) DEFAULT '',
  `download_count` INT UNSIGNED DEFAULT 0,
  `rating` DECIMAL(2,1) DEFAULT 0.0,
  `sort_order` INT DEFAULT 0,
  `is_active` TINYINT(1) DEFAULT 1,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  KEY `idx_category` (`category_id`),
  KEY `idx_active` (`is_active`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 网盘推广链接表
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

-- 点击统计表
CREATE TABLE IF NOT EXISTS `clicks` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `link_id` INT UNSIGNED NOT NULL,
  `ip` VARCHAR(64) DEFAULT '',
  `user_agent` VARCHAR(255) DEFAULT '',
  `referer` VARCHAR(255) DEFAULT '',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  KEY `idx_link_time` (`link_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 默认管理员 (密码 REDACTED_DB_PASS 的 bcrypt 哈希, 由服务器 PHP password_hash 生成)
INSERT IGNORE INTO `users` (`username`, `password`, `nickname`, `role`) VALUES
('zjyzjy', '$2y$12$p/cJv53Q6/AN4qePRcxy9u.zxAmYA61MC3AQqqLQApsXNS4EyLK2m', '风铃管理员', 'admin');

-- 设置表 (版本检测等配置)
CREATE TABLE IF NOT EXISTS `settings` (
    `id` INT AUTO_INCREMENT PRIMARY KEY,
    `key` VARCHAR(64) NOT NULL UNIQUE,
    `value` TEXT,
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 轮播图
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
-- 兼容已有表 (MySQL 5.7 无 ADD COLUMN IF NOT EXISTS)
SET @col_exists = (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='flfxk' AND TABLE_NAME='banners' AND COLUMN_NAME='url');
SET @sql = IF(@col_exists = 0, 'ALTER TABLE `banners` ADD COLUMN `url` VARCHAR(500) DEFAULT \'\' AFTER `app_id`', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- apps 表加整合包字段 (pack_id 指向父整合包, NULL=独立软件)
-- 注意: MySQL 5.7 不支持 ADD COLUMN IF NOT EXISTS, 若已执行过则忽略此行
SET @col_exists = (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='flfxk' AND TABLE_NAME='apps' AND COLUMN_NAME='pack_id');
SET @sql = IF(@col_exists = 0, 'ALTER TABLE `apps` ADD COLUMN `pack_id` INT DEFAULT NULL AFTER `sort_order`', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 置顶/精选标记
SET @col_exists = (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='flfxk' AND TABLE_NAME='apps' AND COLUMN_NAME='is_top');
SET @sql = IF(@col_exists = 0, 'ALTER TABLE `apps` ADD COLUMN `is_top` TINYINT DEFAULT 0 AFTER `pack_id`', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @col_exists = (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='flfxk' AND TABLE_NAME='apps' AND COLUMN_NAME='is_featured');
SET @sql = IF(@col_exists = 0, 'ALTER TABLE `apps` ADD COLUMN `is_featured` TINYINT DEFAULT 0 AFTER `is_top`', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 介绍图片 (JSON 数组) + 投稿人 QQ
SET @col_exists = (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='flfxk' AND TABLE_NAME='apps' AND COLUMN_NAME='screenshots');
SET @sql = IF(@col_exists = 0, 'ALTER TABLE `apps` ADD COLUMN `screenshots` TEXT DEFAULT NULL AFTER `description`', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @col_exists = (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='flfxk' AND TABLE_NAME='apps' AND COLUMN_NAME='contributor_qq');
SET @sql = IF(@col_exists = 0, 'ALTER TABLE `apps` ADD COLUMN `contributor_qq` VARCHAR(20) DEFAULT '''' AFTER `screenshots`', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 默认版本配置 (后续通过管理端更新)
INSERT IGNORE INTO `settings` (`key`, `value`) VALUES
('latest_version', '{"version":"1.0.0","url":"","update_log":""}');


-- 崩溃日志上报 (App 端崩溃自动上传, 管理端「设置→崩溃」tab 查看)
CREATE TABLE IF NOT EXISTS crash_reports (
  id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  device VARCHAR(100) DEFAULT '',
  android_version VARCHAR(30) DEFAULT '',
  app_version VARCHAR(30) DEFAULT '',
  stack TEXT,
  ip VARCHAR(45) DEFAULT '',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 反馈和谐 (App 端「反馈和谐」提交, 管理端「设置→和谐」查看)
CREATE TABLE IF NOT EXISTS harm_reports (
  id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  app_id INT UNSIGNED DEFAULT 0,
  app_name VARCHAR(100) DEFAULT '',
  content TEXT,
  contact VARCHAR(100) DEFAULT '',
  status TINYINT DEFAULT 0,
  ip VARCHAR(45) DEFAULT '',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 软件新版本标志 + 发布日期 (2026-08-03, 2026-08-03 修订为 new_until 到期制, 再修订为纯手动)
-- 「新版本」= new_until 未过期 (is_new 动态 = new_until > NOW(), 不再手工写入)
--   规则 (纯手动, 无任何自动):
--     ① 管理端「新版本标」选「新」→ new_until = now+3天, 3 天后自动回普通 (到期自动消失)
--     ② 管理端选「不标」→ new_until = NULL, 立即取消
--     ③ 改版本号/其他编辑操作 不会 自动标新; 新添加的软件也不自动标新
--   排序: is_top DESC → 带「新」标的在前 → COALESCE(release_date, 创建日期) DESC (按时间, 最近更新的靠前) → id DESC
SET @col_exists = (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='flfxk' AND TABLE_NAME='apps' AND COLUMN_NAME='release_date');
SET @sql = IF(@col_exists = 0, 'ALTER TABLE apps ADD COLUMN release_date DATE DEFAULT NULL AFTER version', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @col_exists = (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='flfxk' AND TABLE_NAME='apps' AND COLUMN_NAME='is_new');
SET @sql = IF(@col_exists = 0, 'ALTER TABLE apps ADD COLUMN is_new TINYINT DEFAULT 0 AFTER release_date', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 「新」标到期时间 (NULL=无标, 到期自动消失; 2026-08-03 新规则核心字段)
SET @col_exists = (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='flfxk' AND TABLE_NAME='apps' AND COLUMN_NAME='new_until');
SET @sql = IF(@col_exists = 0, 'ALTER TABLE apps ADD COLUMN new_until DATETIME DEFAULT NULL AFTER is_new', 'SELECT 1');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 存量数据: ①老软件没发布日期 → 按创建日期补 (只补一次, 之后新增由管理端填)
UPDATE apps SET release_date = DATE(created_at) WHERE release_date IS NULL;
-- ②旧规则下「新」的软件 (发布日期在 3 天内) → 转成 new_until = now+3天, 保持线上连续, 到期自动消失
UPDATE apps SET new_until = DATE_ADD(NOW(), INTERVAL 3 DAY)
WHERE new_until IS NULL AND release_date IS NOT NULL AND release_date >= DATE_SUB(CURDATE(), INTERVAL 2 DAY);

-- ============ 运行时依赖表 (旧库早已存在, 新库必须补建) ============
-- 缺 sessions 会让登录后的 current_user() 直接 500; 缺 ws_client_msgs 会让 fengling-ws 轮询报错。

-- 登录会话 (多设备 token; api.php 与 fengling-ws 都查这张表)
CREATE TABLE IF NOT EXISTS `sessions` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `user_id` INT UNSIGNED NOT NULL,
  `token` VARCHAR(64) NOT NULL,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  KEY `idx_token` (`token`),
  KEY `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- WS 发送幂等映射 (client_msg_id -> 已落库消息 id)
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

-- 投稿人名单 (公开接口 contributors 与后台投稿管理)
CREATE TABLE IF NOT EXISTS `contributors` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `qq` VARCHAR(20) NOT NULL DEFAULT '',
  `name` VARCHAR(50) NOT NULL DEFAULT '',
  `bio` VARCHAR(255) NOT NULL DEFAULT '',
  `sort_order` INT NOT NULL DEFAULT 0,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_qq` (`qq`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 球球号查询缓存 (player_query / admin_player_cache_*)
-- 字段与 origin/main 的 tools/install_player_cache.php 保持一致, 避免两边建表漂移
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

-- 软件评论 (comments / comment_add / comment_delete / comment_admin_list)
-- 同一用户对同一 app 只保留一条：uk_app_user 让 UPSERT 成立，并发提交也不会写出重复行。
-- created_at 记录"最后一次提交时间"（编辑评论时会刷新），同时用作 60 秒限频的判据。
CREATE TABLE IF NOT EXISTS `app_comments` (
  `id` INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `app_id` INT UNSIGNED NOT NULL,
  `user_id` INT UNSIGNED NOT NULL,
  `rating` TINYINT UNSIGNED NULL COMMENT '1-5, 可为空',
  `content` VARCHAR(1000) NOT NULL,
  `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '最后一次提交时间(编辑会刷新, 用于 60 秒限频)',
  `is_deleted` TINYINT(1) NOT NULL DEFAULT 0,
  KEY `idx_app` (`app_id`, `is_deleted`, `id`),
  KEY `idx_user` (`user_id`),
  UNIQUE KEY `uk_app_user` (`app_id`, `user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
