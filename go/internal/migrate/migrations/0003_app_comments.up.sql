-- 0003_app_comments.up.sql — 软件评论表。
--
-- 只新增一张表：不改任何已有表/列/索引，也不写（清理）任何现有数据，可重复执行。
-- 与 schema.sql 追加的 CREATE TABLE 一致。
--
-- 设计说明：
-- - uk_app_user(app_id, user_id) 是原设计 DDL 之外补的唯一键：comment_add 用
--   INSERT .. ON DUPLICATE KEY UPDATE 实现「同一用户同一 app 只保留一条」，
--   没有它并发提交会写出重复行。
-- - created_at 记录「最后一次提交时间」（编辑评论会刷新），同时也是 60 秒限频的判据。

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
