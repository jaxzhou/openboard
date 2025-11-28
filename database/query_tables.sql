-- 查询表
CREATE TABLE IF NOT EXISTS queries (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    title VARCHAR(100) NOT NULL COMMENT '查询标题',
    description TEXT COMMENT '查询描述',
    type VARCHAR(20) NOT NULL COMMENT '查询类型: select, aggregate',
    metadata_id BIGINT NOT NULL COMMENT '关联的元数据ID',
    config JSON NOT NULL COMMENT '查询配置',
    `sql` TEXT NOT NULL COMMENT '生成的SQL语句',
    created_by BIGINT NOT NULL COMMENT '创建者ID',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    INDEX idx_metadata_id (metadata_id),
    INDEX idx_created_by (created_by),
    INDEX idx_type (type),
    FOREIGN KEY (metadata_id) REFERENCES metadata(id) ON DELETE CASCADE,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='查询表';

-- 查询执行历史表（可选，用于记录查询执行历史）
CREATE TABLE IF NOT EXISTS query_execution_history (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    query_id BIGINT NOT NULL COMMENT '查询ID',
    executed_by BIGINT NOT NULL COMMENT '执行者ID',
    `sql` TEXT NOT NULL COMMENT '执行的SQL',
    execution_time_ms BIGINT COMMENT '执行时间（毫秒）',
    result_count BIGINT COMMENT '结果数量',
    status VARCHAR(20) NOT NULL COMMENT '执行状态: success, error',
    error_message TEXT COMMENT '错误信息',
    executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '执行时间',
    
    INDEX idx_query_id (query_id),
    INDEX idx_executed_by (executed_by),
    INDEX idx_executed_at (executed_at),
    FOREIGN KEY (query_id) REFERENCES queries(id) ON DELETE CASCADE,
    FOREIGN KEY (executed_by) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='查询执行历史表';