-- 更新数据源表结构，添加独立的连接参数字段
USE openboard;
ALTER TABLE data_sources
ADD COLUMN host VARCHAR(255) AFTER type,
ADD COLUMN port VARCHAR(10) AFTER host,
ADD COLUMN username VARCHAR(255) AFTER port,
ADD COLUMN password VARCHAR(255) AFTER username,
ADD COLUMN `database` VARCHAR(255) AFTER password,
ADD COLUMN ssl_mode VARCHAR(50) DEFAULT 'disable' AFTER `database`;

-- 为已有数据填充默认值
UPDATE data_sources SET 
    host = 'localhost',
    port = CASE 
        WHEN type = 'mysql' THEN '3306'
        WHEN type = 'postgres' THEN '5432'
        ELSE ''
    END,
    ssl_mode = 'disable'
WHERE host IS NULL;

-- 可选：如果需要保留connection_url作为兼容，可以添加注释说明
-- ALTER TABLE data_sources MODIFY COLUMN connection_url TEXT COMMENT '保留字段，使用独立字段存储连接参数';