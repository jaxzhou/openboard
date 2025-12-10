-- OpenBoard 系统初始化 SQL 脚本
-- 适用于 MySQL (已修复兼容性问题)

-- 1. 创建用户表
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,  -- 修改为MySQL兼容的自增类型
    username VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'user' NOT NULL,  -- admin, user
    status VARCHAR(20) DEFAULT 'active' NOT NULL,  -- active, inactive
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 2. 创建数据源表
CREATE TABLE IF NOT EXISTS data_sources (
    id INT AUTO_INCREMENT PRIMARY KEY,  -- 修改为MySQL兼容的自增类型
    name VARCHAR(255) NOT NULL UNIQUE,
    type VARCHAR(50) NOT NULL,  -- mysql, postgres, sqlite, etc.
    connection_url TEXT NOT NULL,  -- 加密存储的连接字符串
    description TEXT,
    is_active TINYINT(1) DEFAULT 1 NOT NULL,  -- MySQL使用TINYINT(1)替代BOOLEAN
    created_by INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    FOREIGN KEY (created_by) REFERENCES users(id)  -- 修改外键语法为MySQL兼容
);

-- 添加索引 (MySQL兼容语法)
CREATE INDEX idx_data_sources_deleted_at ON data_sources(deleted_at);

-- 3. 创建SQL查询历史表
CREATE TABLE IF NOT EXISTS sql_queries (
    id INT AUTO_INCREMENT PRIMARY KEY,  -- 修改为MySQL兼容的自增类型
    user_id INT NOT NULL,
    datasource_id INT NOT NULL,
    query TEXT NOT NULL,
    result_preview TEXT,
    status VARCHAR(20),  -- success, error, running
    error TEXT,
    runtime FLOAT,  -- 执行时间（秒）
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),  -- 修改外键语法为MySQL兼容
    FOREIGN KEY (datasource_id) REFERENCES data_sources(id)
);

-- 添加索引 (MySQL兼容语法)
CREATE INDEX idx_sql_queries_user_id ON sql_queries(user_id);
CREATE INDEX idx_sql_queries_datasource_id ON sql_queries(datasource_id);
CREATE INDEX idx_sql_queries_deleted_at ON sql_queries(deleted_at);

-- 4. 创建图表表
CREATE TABLE IF NOT EXISTS charts (
    id INT AUTO_INCREMENT PRIMARY KEY,  -- 修改为MySQL兼容的自增类型
    title VARCHAR(255) NOT NULL,
    description VARCHAR(1000),
    type VARCHAR(50) NOT NULL,  -- bar, line, pie, table, scatter, heatmap, pivot, map
    data_source_id INT NOT NULL,
    sql_query TEXT NOT NULL,
    config JSON NOT NULL,  -- 修改为MySQL兼容的JSON类型
    created_by INT NOT NULL,
    updated_by INT NOT NULL,
    is_public TINYINT(1) DEFAULT 0 NOT NULL,  -- MySQL使用TINYINT(1)替代BOOLEAN
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (data_source_id) REFERENCES data_sources(id),  -- 修改外键语法为MySQL兼容
    FOREIGN KEY (created_by) REFERENCES users(id),
    FOREIGN KEY (updated_by) REFERENCES users(id)
);

-- 添加索引 (MySQL兼容语法)
CREATE INDEX idx_charts_data_source_id ON charts(data_source_id);
CREATE INDEX idx_charts_created_by ON charts(created_by);
CREATE INDEX idx_charts_updated_by ON charts(updated_by);

-- 5. 创建仪表板表
CREATE TABLE IF NOT EXISTS dashboards (
    id INT AUTO_INCREMENT PRIMARY KEY,  -- 修改为MySQL兼容的自增类型
    title VARCHAR(255) NOT NULL,
    description VARCHAR(1000),
    layout JSON NOT NULL,  -- 修改为MySQL兼容的JSON类型
    config JSON,  -- 修改为MySQL兼容的JSON类型
    created_by INT NOT NULL,
    updated_by INT NOT NULL,
    is_public TINYINT(1) DEFAULT 0 NOT NULL,  -- MySQL使用TINYINT(1)替代BOOLEAN
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    FOREIGN KEY (created_by) REFERENCES users(id),  -- 修改外键语法为MySQL兼容
    FOREIGN KEY (updated_by) REFERENCES users(id)
);

-- 添加索引 (MySQL兼容语法)
CREATE INDEX idx_dashboards_created_by ON dashboards(created_by);
CREATE INDEX idx_dashboards_updated_by ON dashboards(updated_by);
CREATE INDEX idx_dashboards_deleted_at ON dashboards(deleted_at);

-- 6. 创建仪表板部件表
CREATE TABLE IF NOT EXISTS widgets (
    id INT AUTO_INCREMENT PRIMARY KEY,  -- 修改为MySQL兼容的自增类型
    dashboard_id INT NOT NULL,
    chart_id INT NOT NULL,
    title VARCHAR(255) NOT NULL,
    position JSON NOT NULL,  -- 修改为MySQL兼容的JSON类型
    config JSON,  -- 修改为MySQL兼容的JSON类型
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    FOREIGN KEY (dashboard_id) REFERENCES dashboards(id),  -- 修改外键语法为MySQL兼容
    FOREIGN KEY (chart_id) REFERENCES charts(id)
);

-- 添加索引 (MySQL兼容语法)
CREATE INDEX idx_widgets_dashboard_id ON widgets(dashboard_id);
CREATE INDEX idx_widgets_chart_id ON widgets(chart_id);
CREATE INDEX idx_widgets_deleted_at ON widgets(deleted_at);

-- 7. 创建身份验证令牌表
CREATE TABLE IF NOT EXISTS auth_tokens (
    id INT AUTO_INCREMENT PRIMARY KEY,  -- 修改为MySQL兼容的自增类型
    user_id INT NOT NULL,
    token VARCHAR(512) NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)  -- 修改外键语法为MySQL兼容
);

-- 添加索引 (MySQL兼容语法)
CREATE INDEX idx_auth_tokens_user_id ON auth_tokens(user_id);
CREATE INDEX idx_auth_tokens_expires_at ON auth_tokens(expires_at);

-- 兼容性说明：
-- 1. 脚本已针对 MySQL 进行优化
-- 2. 已将所有 SERIAL 类型修改为 INT AUTO_INCREMENT
-- 3. 已将所有 JSONB 类型修改为 JSON
-- 4. 已将 BOOLEAN 类型修改为 TINYINT(1)
-- 5. 已调整外键约束语法为 MySQL 兼容格式
-- 6. 已移除 PostgreSQL 特有的索引语法

-- 初始化数据将在下一部分添加

-- 第二部分：系统初始化数据

-- 1. 添加默认管理员用户
-- 注意：以下密码是 'admin123' 的 bcrypt 哈希值
-- 在生产环境中，请务必修改为安全的密码
INSERT INTO users (username, email, password_hash, role, status)
VALUES (
    'admin',
    'admin@example.com',
    '$2a$10$Yigd7HtEmIcdd7ByK5NmDOjHwsN3l4PaHdmcx4s.8s7n.uAAZbyJm',
    'admin',
    'active'
);

-- 2. 添加示例用户
INSERT INTO users (username, email, password_hash, role, status)
VALUES (
    'demo',
    'demo@example.com',
    '$2a$10$Yigd7HtEmIcdd7ByK5NmDOjHwsN3l4PaHdmcx4s.8s7n.uAAZbyJm',
    'user',
    'active'
);

-- 3. 添加示例数据源（仅作演示，实际使用时需要替换）
-- 注意：实际部署时，连接字符串应该经过加密处理
-- 这里仅使用占位符作为示例
INSERT INTO data_sources (name, type, connection_url, description, is_active, created_by)
VALUES (
    '示例PostgreSQL',
    'postgres',
    'postgres://username:password@localhost:5432/exampledb',
    '用于演示的PostgreSQL数据源',
    false,  -- 默认禁用，需要用户手动配置
    1  -- admin用户ID
);

INSERT INTO data_sources (name, type, connection_url, description, is_active, created_by)
VALUES (
    '示例MySQL',
    'mysql',
    'mysql://username:password@localhost:3306/exampledb',
    '用于演示的MySQL数据源',
    false,  -- 默认禁用，需要用户手动配置
    1  -- admin用户ID
);

-- 4. 创建示例仪表板（当系统有实际数据后使用）
-- 以下注释掉的部分可以在系统有实际数据后取消注释
/*
INSERT INTO dashboards (title, description, layout, config, created_by, updated_by, is_public)
VALUES (
    '系统概览',
    '系统数据总览仪表板',
    '{"version": "1.0", "items": []}',
    '{"theme": "light"}',
    1,
    1,
    true
);
*/

-- 初始化完成后的使用说明
-- 1. 管理员账户：用户名 admin，密码 admin123
-- 2. 普通用户：用户名 demo，密码 admin123
-- 3. 登录后请立即修改密码
-- 4. 请在管理界面配置实际的数据源连接信息

-- 执行说明：
-- PostgreSQL: psql -h localhost -U postgres -d openboard -f init.sql
-- MySQL: mysql -h localhost -u root -p openboard < init.sql