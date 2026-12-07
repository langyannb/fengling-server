-- 0003_app_comments.down.sql — 撤销 0003：删掉本次新建的 app_comments 表。
-- 这一步会丢评论数据；只用于测试库或确认要回滚的环境。

DROP TABLE IF EXISTS `app_comments`;
