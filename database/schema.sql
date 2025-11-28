-- OpenBoard 数据库初始化脚本

CREATE DATABASE IF NOT EXISTS openboard CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE openboard;

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_username (username),
    INDEX idx_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 数据源表
CREATE TABLE IF NOT EXISTS data_sources (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    type VARCHAR(20) NOT NULL,
    host VARCHAR(255) NOT NULL,
    port INT NOT NULL,
    username VARCHAR(100) NOT NULL,
    password VARCHAR(255) NOT NULL,
    db_name VARCHAR(100) NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_by BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_name (name),
    INDEX idx_type (type),
    INDEX idx_created_by (created_by),
    INDEX idx_is_active (is_active),
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 元数据表
CREATE TABLE IF NOT EXISTS metadata (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    data_source_id BIGINT NOT NULL,
    type VARCHAR(20) NOT NULL COMMENT '元数据类型: table, view, column, index, relation',
    name VARCHAR(255) NOT NULL,
    `schema` VARCHAR(100) DEFAULT '',
    parent_id BIGINT NULL,
    properties JSON COMMENT 'JSON格式的额外属性',
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_data_source_id (data_source_id),
    INDEX idx_type (type),
    INDEX idx_name (name),
    INDEX idx_schema (`schema`),
    INDEX idx_parent_id (parent_id),
    FOREIGN KEY (data_source_id) REFERENCES data_sources(id) ON DELETE CASCADE,
    FOREIGN KEY (parent_id) REFERENCES metadata(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 元数据列信息表
CREATE TABLE IF NOT EXISTS metadata_columns (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    table_id BIGINT NOT NULL COMMENT '关联的表/视图元数据ID',
    data_source_id BIGINT NOT NULL,
    name VARCHAR(255) NOT NULL COMMENT '列名',
    data_type VARCHAR(100) NOT NULL COMMENT '数据类型',
    data_length INT DEFAULT NULL COMMENT '数据长度',
    data_precision INT DEFAULT NULL COMMENT '数值精度',
    data_scale INT DEFAULT NULL COMMENT '小数位数',
    is_nullable BOOLEAN DEFAULT TRUE COMMENT '是否可为空',
    is_primary_key BOOLEAN DEFAULT FALSE COMMENT '是否为主键',
    is_unique BOOLEAN DEFAULT FALSE COMMENT '是否唯一',
    is_auto_increment BOOLEAN DEFAULT FALSE COMMENT '是否自增',
    default_value TEXT DEFAULT NULL COMMENT '默认值',
    column_comment TEXT DEFAULT NULL COMMENT '列注释',
    ordinal_position INT DEFAULT 0 COMMENT '列位置',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_table_id (table_id),
    INDEX idx_data_source_id (data_source_id),
    INDEX idx_name (name),
    INDEX idx_data_type (data_type),
    FOREIGN KEY (table_id) REFERENCES metadata(id) ON DELETE CASCADE,
    FOREIGN KEY (data_source_id) REFERENCES data_sources(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 插入测试用户（可选）
INSERT IGNORE INTO users (username, email, password) VALUES 
('admin', 'admin@openboard.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi'), -- password
('testuser', 'test@openboard.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi'); -- password