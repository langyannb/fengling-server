<?php
/**
 * 球球号查询缓存表: player_cache
 * 幂等: 重复执行安全
 */
require_once __DIR__ . '/../config.php';
$db = db();
$out = [];
$exists = $db->query("SHOW TABLES LIKE 'player_cache'")->fetch();
if (!$exists) {
    $db->exec("CREATE TABLE player_cache (
        qiu_id VARCHAR(40) NOT NULL COMMENT '球球号',
        username VARCHAR(80) NOT NULL DEFAULT '' COMMENT '游戏昵称',
        avatar VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像 URL',
        rank_no BIGINT NOT NULL DEFAULT 0 COMMENT '排名',
        rank_text VARCHAR(60) NOT NULL DEFAULT '' COMMENT '排名文字(如 1324171794)',
        level VARCHAR(60) NOT NULL DEFAULT '' COMMENT '当前段位',
        max_level VARCHAR(60) NOT NULL DEFAULT '' COMMENT '最高段位',
        record_json MEDIUMTEXT NULL COMMENT '战绩(JSON)',
        raw_json MEDIUMTEXT NULL COMMENT '上游原始返回(JSON)',
        updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
        PRIMARY KEY (qiu_id),
        KEY idx_username (username)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci");
    $out[] = '[表] player_cache 已创建';
} else {
    $out[] = '[表] player_cache 已存在';
}
foreach ($out as $l) echo $l . PHP_EOL;
echo 'DONE' . PHP_EOL;
