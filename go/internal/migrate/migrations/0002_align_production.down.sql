-- 0002_align_production.down.sql — roll back exactly what 0002 added.
--
-- Reads `_schema_align_journal` (written by the up migration) and executes each recorded
-- undo statement in reverse order. Objects that already existed before 0002 are never
-- touched; on a database that already matched the baseline the journal is empty and this
-- file does nothing.
--
-- Run with the mariadb client (the DELIMITER lines matter). Do NOT feed this file to
-- migrate.Statements(): it is a stored procedure, not a plain statement list.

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

DROP TABLE IF EXISTS `_schema_align_0002_after`;
DROP TABLE IF EXISTS `_schema_align_0002_before`;

DROP PROCEDURE IF EXISTS `_schema_align_0002_down`;
DELIMITER $$
CREATE PROCEDURE `_schema_align_0002_down`()
BEGIN
  DECLARE done INT DEFAULT 0;
  DECLARE stmt TEXT;
  DECLARE cur CURSOR FOR
    SELECT `undo` FROM `_schema_align_journal`
     WHERE `migration` = '0002_align_production' ORDER BY `id` DESC;
  DECLARE CONTINUE HANDLER FOR NOT FOUND SET done = 1;
  OPEN cur;
  loop_undo: LOOP
    FETCH cur INTO stmt;
    IF done = 1 THEN LEAVE loop_undo; END IF;
    SET @ddl = stmt;
    PREPARE s FROM @ddl;
    EXECUTE s;
    DEALLOCATE PREPARE s;
  END LOOP;
  CLOSE cur;
  DELETE FROM `_schema_align_journal` WHERE `migration` = '0002_align_production';
END$$
DELIMITER ;

CALL `_schema_align_0002_down`();
DROP PROCEDURE IF EXISTS `_schema_align_0002_down`;
