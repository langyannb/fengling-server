-- 0001_init.down.sql — drops the 28 tables created by 0001_init.up.sql.
-- schema_migrations is owned by the migration loader and is left in place.

DROP TABLE IF EXISTS `lottery_draws`;
DROP TABLE IF EXISTS `lottery_codes`;
DROP TABLE IF EXISTS `lottery_prizes`;
DROP TABLE IF EXISTS `social_pm_reads`;
DROP TABLE IF EXISTS `social_pm_messages`;
DROP TABLE IF EXISTS `social_pms`;
DROP TABLE IF EXISTS `social_user_mutes`;
DROP TABLE IF EXISTS `social_reads`;
DROP TABLE IF EXISTS `social_mutes`;
DROP TABLE IF EXISTS `social_group_members`;
DROP TABLE IF EXISTS `captcha_codes`;
DROP TABLE IF EXISTS `notifications`;
DROP TABLE IF EXISTS `social_messages`;
DROP TABLE IF EXISTS `social_groups`;
DROP TABLE IF EXISTS `email_codes`;
DROP TABLE IF EXISTS `player_cache`;
DROP TABLE IF EXISTS `contributors`;
DROP TABLE IF EXISTS `ws_client_msgs`;
DROP TABLE IF EXISTS `sessions`;
DROP TABLE IF EXISTS `harm_reports`;
DROP TABLE IF EXISTS `crash_reports`;
DROP TABLE IF EXISTS `banners`;
DROP TABLE IF EXISTS `settings`;
DROP TABLE IF EXISTS `clicks`;
DROP TABLE IF EXISTS `pan_links`;
DROP TABLE IF EXISTS `apps`;
DROP TABLE IF EXISTS `categories`;
DROP TABLE IF EXISTS `users`;
