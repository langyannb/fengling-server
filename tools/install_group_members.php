<?php
/**
 * 群成员体系迁移 (幂等, 可重复执行, 结果一致)
 *  1) 建表 social_group_members (群成员)
 *  2) social_messages 加列 msg_type (''/text = 普通消息, system = 系统消息)
 *  3) 回填: 仅管理员 (users.role='admin') -> 所有现有群, 角色 owner (INSERT IGNORE, 幂等)
 *     ⚠ 不再回填普通用户: 普通成员一律走「加入群聊」流程。
 *     旧版用 CROSS JOIN users 把所有用户塞进所有群, 生产踩过: 成员行变成笛卡尔积,
 *     越权过滤随之失效 (已人工清理 166 行)。
 *  3.5) 检测: 成员数接近活跃用户总数的群, 打印 WARNING 与核对 SQL (只提示, 不自动删数据)
 *
 * 用法: cd 站点根目录 && php tools/install_group_members.php
 * 关键: 回填用 INSERT IGNORE + 唯一键 uk_group_user, 跑两次不会重复插, 也不会覆盖已有 role/joined_at
 */
require_once __DIR__ . '/../config.php';

$db  = db();
$log = [];

function col_exists(PDO $db, string $table, string $col): bool
{
    $st = $db->prepare("SELECT COLUMN_NAME FROM information_schema.COLUMNS
                         WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?");
    $st->execute([$table, $col]);
    return (bool)$st->fetchColumn();
}

function table_exists(PDO $db, string $table): bool
{
    $st = $db->prepare("SELECT TABLE_NAME FROM information_schema.TABLES
                         WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?");
    $st->execute([$table]);
    return (bool)$st->fetchColumn();
}

// ---------- 1. 建表 social_group_members ----------
if (table_exists($db, 'social_group_members')) {
    $log[] = '[表] social_group_members 已存在, 跳过 CREATE';
} else {
    $db->exec("CREATE TABLE IF NOT EXISTS `social_group_members` (
      `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
      `group_id` INT UNSIGNED NOT NULL,
      `user_id` INT UNSIGNED NOT NULL,
      `role` VARCHAR(16) NOT NULL DEFAULT 'member' COMMENT 'owner/admin/member',
      `joined_at` DATETIME NOT NULL,
      PRIMARY KEY (`id`),
      UNIQUE KEY `uk_group_user` (`group_id`, `user_id`),
      KEY `idx_user` (`user_id`)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4");
    $log[] = '[表] social_group_members 已创建 OK';
}
$cnt = (int)$db->query('SELECT COUNT(*) FROM social_group_members')->fetchColumn();
$log[] = '[表] social_group_members 当前行数: ' . $cnt . ' OK';

// ---------- 2. social_messages.msg_type ----------
if (col_exists($db, 'social_messages', 'msg_type')) {
    $log[] = '[列] social_messages.msg_type 已存在, 跳过 ALTER';
} else {
    $db->exec("ALTER TABLE `social_messages` ADD COLUMN `msg_type` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '空/text=普通消息, system=系统消息'");
    $log[] = '[列] social_messages.msg_type 已新增 OK';
}
if (col_exists($db, 'social_messages', 'msg_type')) {
    $log[] = '[列] social_messages.msg_type 校验 OK';
} else {
    $log[] = '[列] social_messages.msg_type 校验失败 !!';
    foreach ($log as $l) echo $l . PHP_EOL;
    exit(1);
}

// ---------- 3. 回填: 仅管理员 -> 所有群 (owner) ----------
// 只回填管理员。普通用户不再建成员行, 由「加入群聊」流程写入, 避免退化成 users x groups 笛卡尔积。
$adminTotal = (int)$db->query("SELECT COUNT(*) FROM users WHERE role = 'admin'")->fetchColumn();
$grpTotal   = (int)$db->query('SELECT COUNT(*) FROM social_groups')->fetchColumn();
$before     = (int)$db->query('SELECT COUNT(*) FROM social_group_members')->fetchColumn();
$log[] = '[回填] 管理员=' . $adminTotal . ', 群=' . $grpTotal . ', 回填前成员行=' . $before;
$log[] = '[提示] 本脚本不再回填普通成员, 普通用户需自行加入群聊';

$ins = $db->exec("INSERT IGNORE INTO `social_group_members` (`group_id`, `user_id`, `role`, `joined_at`)
                  SELECT g.`id`, u.`id`, 'owner', NOW()
                    FROM `social_groups` g JOIN `users` u ON u.`role` = 'admin'");
$after = (int)$db->query('SELECT COUNT(*) FROM social_group_members')->fetchColumn();
$log[] = '[回填] 本次新插入 ' . (int)$ins . ' 行, 回填后成员行=' . $after . ' OK';

// 校验: 每个 (群, 管理员) 都必须有成员行; 普通用户缺失属正常, 不再检查
$missing = (int)$db->query("SELECT COUNT(*) FROM (SELECT g.id AS gid, u.id AS uid FROM social_groups g JOIN users u ON u.role = 'admin') t
                             LEFT JOIN social_group_members m ON m.group_id = t.gid AND m.user_id = t.uid
                             WHERE m.id IS NULL")->fetchColumn();
$log[] = '[校验] 管理员成员行缺失(应为 0): ' . $missing;
if ($missing !== 0) { foreach ($log as $l) echo $l . PHP_EOL; exit(1); }

// ---------- 3.5 检测: 疑似历史全量回填残留 (只报警, 不删数据) ----------
$activeUsers = (int)$db->query('SELECT COUNT(*) FROM users WHERE is_active = 1')->fetchColumn();
$threshold   = max(10, (int)ceil($activeUsers * 0.9));
$st = $db->prepare('SELECT g.id, g.name, COUNT(m.id) AS c
                      FROM social_groups g LEFT JOIN social_group_members m ON m.group_id = g.id
                     GROUP BY g.id, g.name HAVING c >= ? ORDER BY c DESC');
$st->execute([$threshold]);
foreach ($st->fetchAll() as $r) {
    $log[] = '[WARNING] 群 #' . $r['id'] . ' ' . $r['name'] . ' 成员数=' . $r['c']
           . ' 已接近活跃用户总数=' . $activeUsers . ', 疑似历史全量回填残留, 请人工核对';
    $log[] = '[WARNING] 核对 SQL: SELECT m.user_id, u.username, u.role, m.role, m.joined_at'
           . ' FROM social_group_members m JOIN users u ON u.id = m.user_id'
           . ' WHERE m.group_id = ' . (int)$r['id'] . ' ORDER BY m.id;';
}

// ---------- 4. 结构与统计 ----------
$log[] = '[统计] 角色分布: ' . json_encode(
    $db->query('SELECT role, COUNT(*) AS c FROM social_group_members GROUP BY role ORDER BY role')
       ->fetchAll(PDO::FETCH_KEY_PAIR), JSON_UNESCAPED_UNICODE);
$log[] = '[结构] social_group_members: ' . implode(', ',
    $db->query('SHOW COLUMNS FROM social_group_members')->fetchAll(PDO::FETCH_COLUMN));
$log[] = '[结构] social_messages: ' . implode(', ',
    $db->query('SHOW COLUMNS FROM social_messages')->fetchAll(PDO::FETCH_COLUMN));

foreach ($db->query('SELECT g.id, g.name, COUNT(m.id) AS c FROM social_groups g
                      LEFT JOIN social_group_members m ON m.group_id = g.id
                     GROUP BY g.id, g.name ORDER BY g.id')->fetchAll() as $r) {
    $log[] = '[群] #' . $r['id'] . ' ' . $r['name'] . ' 成员数=' . $r['c'];
}

foreach ($log as $l) echo $l . PHP_EOL;
echo 'DONE' . PHP_EOL;
