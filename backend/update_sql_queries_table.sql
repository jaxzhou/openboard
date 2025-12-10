-- 更新sql_queries表结构，添加name和query_params字段
USE openboard;

-- 添加name字段，用于标识查询名称
ALTER TABLE sql_queries
ADD COLUMN name VARCHAR(255) NOT NULL DEFAULT '';

-- 添加query_params字段，用于存储查询构建器参数
ALTER TABLE sql_queries
ADD COLUMN query_params TEXT;

-- 为name字段添加索引
CREATE INDEX idx_sql_queries_name ON sql_queries(name);
