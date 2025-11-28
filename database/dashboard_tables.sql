-- 数据表盘和图表相关表

-- 数据表盘表
CREATE TABLE IF NOT EXISTS dashboards (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL COMMENT '表盘名称',
    description TEXT COMMENT '表盘描述',
    layout_config JSON COMMENT '布局配置，包含网格布局信息',
    is_public BOOLEAN DEFAULT FALSE COMMENT '是否公开',
    created_by BIGINT NOT NULL COMMENT '创建者ID',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    INDEX idx_created_by (created_by),
    INDEX idx_is_public (is_public),
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='数据表盘表';

-- 图表表
CREATE TABLE IF NOT EXISTS charts (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    dashboard_id BIGINT NOT NULL COMMENT '所属表盘ID',
    title VARCHAR(100) NOT NULL COMMENT '图表标题',
    description TEXT COMMENT '图表描述',
    chart_type VARCHAR(50) NOT NULL COMMENT '图表类型: line, bar, pie, table, card, gauge等',
    query_id BIGINT COMMENT '关联查询ID',
    query_config JSON COMMENT '图表查询配置（如果不使用保存的查询）',
    chart_config JSON NOT NULL COMMENT '图表配置，包含样式、字段映射等',
    position_x INT DEFAULT 0 COMMENT '在表盘中的X坐标',
    position_y INT DEFAULT 0 COMMENT '在表盘中的Y坐标',
    width INT DEFAULT 6 COMMENT '图表宽度（网格单位）',
    height INT DEFAULT 4 COMMENT '图表高度（网格单位）',
    refresh_interval INT DEFAULT 0 COMMENT '自动刷新间隔（秒），0表示不自动刷新',
    created_by BIGINT NOT NULL COMMENT '创建者ID',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    INDEX idx_dashboard_id (dashboard_id),
    INDEX idx_query_id (query_id),
    INDEX idx_created_by (created_by),
    INDEX idx_chart_type (chart_type),
    FOREIGN KEY (dashboard_id) REFERENCES dashboards(id) ON DELETE CASCADE,
    FOREIGN KEY (query_id) REFERENCES queries(id) ON DELETE SET NULL,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='图表表';

-- 图表数据缓存表（可选，用于提高性能）
CREATE TABLE IF NOT EXISTS chart_data_cache (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    chart_id BIGINT NOT NULL COMMENT '图表ID',
    cache_key VARCHAR(255) NOT NULL COMMENT '缓存键',
    data JSON NOT NULL COMMENT '缓存的数据',
    expires_at TIMESTAMP NOT NULL COMMENT '过期时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    
    UNIQUE KEY uk_chart_cache (chart_id, cache_key),
    INDEX idx_chart_id (chart_id),
    INDEX idx_expires_at (expires_at),
    FOREIGN KEY (chart_id) REFERENCES charts(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='图表数据缓存表';

-- 图表收藏表（可选）
CREATE TABLE IF NOT EXISTS chart_favorites (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL COMMENT '用户ID',
    chart_id BIGINT NOT NULL COMMENT '图表ID',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '收藏时间',
    
    UNIQUE KEY uk_user_chart (user_id, chart_id),
    INDEX idx_user_id (user_id),
    INDEX idx_chart_id (chart_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (chart_id) REFERENCES charts(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='图表收藏表';

-- 表盘分享表（可选）
CREATE TABLE IF NOT EXISTS dashboard_shares (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    dashboard_id BIGINT NOT NULL COMMENT '表盘ID',
    shared_by BIGINT NOT NULL COMMENT '分享者ID',
    shared_with BIGINT NULL COMMENT '被分享者ID（NULL表示公开分享）',
    permission VARCHAR(20) DEFAULT 'read' COMMENT '权限: read, write',
    share_token VARCHAR(255) UNIQUE NULL COMMENT '分享令牌',
    expires_at TIMESTAMP NULL COMMENT '分享过期时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '分享时间',
    
    INDEX idx_dashboard_id (dashboard_id),
    INDEX idx_shared_by (shared_by),
    INDEX idx_shared_with (shared_with),
    INDEX idx_share_token (share_token),
    FOREIGN KEY (dashboard_id) REFERENCES dashboards(id) ON DELETE CASCADE,
    FOREIGN KEY (shared_by) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (shared_with) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='表盘分享表';