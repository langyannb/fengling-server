-- Read-only production precheck. Run before touching the Go service:
--   mysql -uflfxk -p flfxk < deploy/schema-precheck.sql
-- Every statement is SELECT; nothing here writes.
--
-- On 2026-12-07 production returned: 28/28 tables, no missing users/apps
-- columns, users.role already NOT NULL DEFAULT 'user', idx_role_active absent
-- (0002 adds it). An older schema.sql-era install shows the 15 tables and 9
-- users columns missing, which 0002 fills.

SELECT VERSION() AS server_version, DATABASE() AS db;

SELECT 'missing_tables' AS check_name,
       GROUP_CONCAT(t.name ORDER BY t.name) AS detail
FROM (
  SELECT 'users' name UNION ALL SELECT 'categories' UNION ALL SELECT 'apps'
  UNION ALL SELECT 'pan_links' UNION ALL SELECT 'clicks' UNION ALL SELECT 'settings'
  UNION ALL SELECT 'banners' UNION ALL SELECT 'crash_reports' UNION ALL SELECT 'harm_reports'
  UNION ALL SELECT 'sessions' UNION ALL SELECT 'ws_client_msgs' UNION ALL SELECT 'contributors'
  UNION ALL SELECT 'player_cache' UNION ALL SELECT 'email_codes' UNION ALL SELECT 'social_groups'
  UNION ALL SELECT 'social_messages' UNION ALL SELECT 'notifications' UNION ALL SELECT 'captcha_codes'
  UNION ALL SELECT 'social_group_members' UNION ALL SELECT 'social_mutes' UNION ALL SELECT 'social_reads'
  UNION ALL SELECT 'social_user_mutes' UNION ALL SELECT 'social_pms' UNION ALL SELECT 'social_pm_messages'
  UNION ALL SELECT 'social_pm_reads' UNION ALL SELECT 'lottery_prizes' UNION ALL SELECT 'lottery_codes'
  UNION ALL SELECT 'lottery_draws'
) t
LEFT JOIN information_schema.tables it
       ON it.table_schema = DATABASE() AND it.table_name = t.name
WHERE it.table_name IS NULL;

SELECT 'missing_users_columns' AS check_name,
       GROUP_CONCAT(c.name ORDER BY c.name) AS detail
FROM (
  SELECT 'avatar' name UNION ALL SELECT 'bio' UNION ALL SELECT 'email'
  UNION ALL SELECT 'email_verified' UNION ALL SELECT 'last_login_at'
  UNION ALL SELECT 'lottery_day_reset_at' UNION ALL SELECT 'lottery_quota'
  UNION ALL SELECT 'lottery_reset_at' UNION ALL SELECT 'tags'
) c
LEFT JOIN information_schema.columns ic
       ON ic.table_schema = DATABASE() AND ic.table_name = 'users' AND ic.column_name = c.name
WHERE ic.column_name IS NULL;

SELECT 'missing_apps_columns' AS check_name,
       GROUP_CONCAT(c.name ORDER BY c.name) AS detail
FROM (
  SELECT 'release_date' name UNION ALL SELECT 'is_new' UNION ALL SELECT 'new_until'
) c
LEFT JOIN information_schema.columns ic
       ON ic.table_schema = DATABASE() AND ic.table_name = 'apps' AND ic.column_name = c.name
WHERE ic.column_name IS NULL;

SELECT 'users_idx_role_active' AS check_name,
       IF(SUM(s.index_name = 'idx_role_active') > 0, 'present', 'missing') AS detail
FROM information_schema.statistics s
WHERE s.table_schema = DATABASE() AND s.table_name = 'users';

-- Pre-2025 installs still default new users to admin. Anything but
-- NO / 'user' needs the manual fix in RUNBOOK-go-cutover.md §Schema precheck.
SELECT 'users_role_definition' AS check_name,
       CONCAT(IFNULL(c.is_nullable, '?'), ' / ', IFNULL(c.column_default, '<NULL>')) AS detail
FROM information_schema.columns c
WHERE c.table_schema = DATABASE() AND c.table_name = 'users' AND c.column_name = 'role';

SELECT 'row_counts' AS check_name,
       CONCAT('users=', (SELECT COUNT(*) FROM users),
              ' sessions=', (SELECT COUNT(*) FROM sessions),
              ' clicks=', (SELECT COUNT(*) FROM clicks),
              ' notifications=', (SELECT COUNT(*) FROM notifications),
              ' social_messages=', (SELECT COUNT(*) FROM social_messages),
              ' lottery_codes=', (SELECT COUNT(*) FROM lottery_codes)) AS detail;
