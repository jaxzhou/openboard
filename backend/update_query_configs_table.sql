-- 更新query_configs表，移除不需要的title和description字段
ALTER TABLE `query_configs`
  DROP COLUMN `title`,
  DROP COLUMN `description`;