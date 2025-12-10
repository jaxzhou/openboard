-- 更新charts表结构，将data_source_id和sql_query字段替换为query_id字段
USE openboard;

-- 1. 检查并添加query_id字段（如果不存在）
SET @query = IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = 'openboard' AND TABLE_NAME = 'charts' AND COLUMN_NAME = 'query_id') = 0,
  'ALTER TABLE charts ADD COLUMN query_id INT NOT NULL DEFAULT 0;',
  'SELECT "Column query_id already exists."'
);
PREPARE stmt FROM @query;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 2. 检查并添加外键约束（如果不存在）
SET @query = IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE WHERE TABLE_SCHEMA = 'openboard' AND TABLE_NAME = 'charts' AND CONSTRAINT_NAME = 'fk_charts_query_id') = 0,
  'ALTER TABLE charts ADD CONSTRAINT fk_charts_query_id FOREIGN KEY (query_id) REFERENCES saved_queries(id);',
  'SELECT "Constraint fk_charts_query_id already exists."'
);
PREPARE stmt FROM @query;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 3. 检查并删除原有的外键约束（如果存在）
SET @query = IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE WHERE TABLE_SCHEMA = 'openboard' AND TABLE_NAME = 'charts' AND CONSTRAINT_NAME = 'charts_ibfk_1') > 0,
  'ALTER TABLE charts DROP FOREIGN KEY charts_ibfk_1;',
  'SELECT "Constraint charts_ibfk_1 does not exist."'
);
PREPARE stmt FROM @query;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 4. 更新索引
-- 先检查索引是否存在
SET @query = IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = 'openboard' AND TABLE_NAME = 'charts' AND INDEX_NAME = 'idx_charts_data_source_id') > 0,
  'ALTER TABLE charts DROP INDEX idx_charts_data_source_id;',
  'SELECT "Index idx_charts_data_source_id does not exist."'
);
PREPARE stmt FROM @query;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 创建新索引
CREATE INDEX idx_charts_query_id ON charts(query_id);

-- 5. 检查并删除不需要的字段（如果存在）
SET @query = IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = 'openboard' AND TABLE_NAME = 'charts' AND COLUMN_NAME = 'data_source_id') > 0,
  'ALTER TABLE charts DROP COLUMN data_source_id;',
  'SELECT "Column data_source_id does not exist."'
);
PREPARE stmt FROM @query;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @query = IF(
  (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = 'openboard' AND TABLE_NAME = 'charts' AND COLUMN_NAME = 'sql_query') > 0,
  'ALTER TABLE charts DROP COLUMN sql_query;',
  'SELECT "Column sql_query does not exist."'
);
PREPARE stmt FROM @query;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;