-- 图表管理相关表结构重构

-- 创建独立的图表表（不依赖仪表盘）
CREATE TABLE IF NOT EXISTS charts_v2 (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  title VARCHAR(100) NOT NULL COMMENT '图表标题',
  description TEXT COMMENT '图表描述',
  chart_type VARCHAR(50) NOT NULL COMMENT '图表类型: line bar pie scatter area radar gauge table kpi等',
  query_id BIGINT DEFAULT NULL COMMENT '关联查询ID',
  query_config JSON DEFAULT NULL COMMENT '图表查询配置（如果不使用保存的查询）',
  field_mappings JSON DEFAULT NULL COMMENT '字段映射配置',
  chart_config JSON NOT NULL COMMENT '图表配置，包含样式、主题等',
  is_template BOOLEAN DEFAULT FALSE COMMENT '是否为模板',
  is_public BOOLEAN DEFAULT FALSE COMMENT '是否公开',
  is_draft BOOLEAN DEFAULT FALSE COMMENT '是否为草稿',
  tags JSON DEFAULT NULL COMMENT '图表标签',
  created_by BIGINT NOT NULL COMMENT '创建者ID',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  
  INDEX idx_chart_type (chart_type),
  INDEX idx_created_by (created_by),
  INDEX idx_is_template (is_template),
  INDEX idx_is_public (is_public),
  INDEX idx_is_draft (is_draft),
  INDEX idx_created_at (created_at),
  CONSTRAINT fk_charts_v2_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_charts_v2_query_id FOREIGN KEY (query_id) REFERENCES queries(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='图表表v2';

-- 图表模板表
CREATE TABLE IF NOT EXISTS chart_templates (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(100) NOT NULL COMMENT '模板名称',
  description TEXT COMMENT '模板描述',
  category VARCHAR(50) NOT NULL COMMENT '模板分类',
  chart_type VARCHAR(50) NOT NULL COMMENT '图表类型',
  thumbnail VARCHAR(255) DEFAULT NULL COMMENT '缩略图URL',
  config JSON NOT NULL COMMENT '模板配置',
  is_system BOOLEAN DEFAULT FALSE COMMENT '是否系统模板',
  usage_count INT DEFAULT 0 COMMENT '使用次数',
  created_by BIGINT NOT NULL COMMENT '创建者ID',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  
  INDEX idx_category (category),
  INDEX idx_chart_type (chart_type),
  INDEX idx_is_system (is_system),
  INDEX idx_usage_count (usage_count),
  CONSTRAINT fk_chart_templates_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='图表模板表';

-- 图表收藏表
CREATE TABLE IF NOT EXISTS chart_favorites (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NOT NULL COMMENT '用户ID',
  chart_id BIGINT NOT NULL COMMENT '图表ID',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '收藏时间',
  
  UNIQUE KEY uk_user_chart (user_id, chart_id),
  INDEX idx_user_id (user_id),
  INDEX idx_chart_id (chart_id),
  CONSTRAINT fk_chart_favorites_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_chart_favorites_chart_id FOREIGN KEY (chart_id) REFERENCES charts_v2(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='图表收藏表';

-- 图表评论表
CREATE TABLE IF NOT EXISTS chart_comments (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  chart_id BIGINT NOT NULL COMMENT '图表ID',
  user_id BIGINT NOT NULL COMMENT '用户ID',
  content TEXT NOT NULL COMMENT '评论内容',
  parent_id BIGINT DEFAULT NULL COMMENT '父评论ID（用于回复）',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  
  INDEX idx_chart_id (chart_id),
  INDEX idx_user_id (user_id),
  INDEX idx_parent_id (parent_id),
  INDEX idx_created_at (created_at),
  CONSTRAINT fk_chart_comments_chart_id FOREIGN KEY (chart_id) REFERENCES charts_v2(id) ON DELETE CASCADE,
  CONSTRAINT fk_chart_comments_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_chart_comments_parent_id FOREIGN KEY (parent_id) REFERENCES chart_comments(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='图表评论表';

-- 图表版本历史表
CREATE TABLE IF NOT EXISTS chart_versions (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  chart_id BIGINT NOT NULL COMMENT '图表ID',
  version_number INT NOT NULL COMMENT '版本号',
  title VARCHAR(100) NOT NULL COMMENT '版本标题',
  description TEXT COMMENT '版本描述',
  config JSON NOT NULL COMMENT '版本配置',
  change_summary TEXT COMMENT '变更摘要',
  created_by BIGINT NOT NULL COMMENT '创建者ID',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  
  UNIQUE KEY uk_chart_version (chart_id, version_number),
  INDEX idx_chart_id (chart_id),
  INDEX idx_created_by (created_by),
  INDEX idx_created_at (created_at),
  CONSTRAINT fk_chart_versions_chart_id FOREIGN KEY (chart_id) REFERENCES charts_v2(id) ON DELETE CASCADE,
  CONSTRAINT fk_chart_versions_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='图表版本历史表';

-- 图表使用统计表
CREATE TABLE IF NOT EXISTS chart_usage_stats (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  chart_id BIGINT NOT NULL COMMENT '图表ID',
  user_id BIGINT DEFAULT NULL COMMENT '用户ID（可为空，表示匿名访问）',
  action_type VARCHAR(50) NOT NULL COMMENT '操作类型: view, edit, export, share等',
  dashboard_id BIGINT DEFAULT NULL COMMENT '所在仪表盘ID（如果在仪表盘中访问）',
  ip_address VARCHAR(45) DEFAULT NULL COMMENT 'IP地址',
  user_agent TEXT DEFAULT NULL COMMENT '用户代理',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '访问时间',
  
  INDEX idx_chart_id (chart_id),
  INDEX idx_user_id (user_id),
  INDEX idx_action_type (action_type),
  INDEX idx_dashboard_id (dashboard_id),
  INDEX idx_created_at (created_at),
  CONSTRAINT fk_chart_usage_stats_chart_id FOREIGN KEY (chart_id) REFERENCES charts_v2(id) ON DELETE CASCADE,
  CONSTRAINT fk_chart_usage_stats_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL,
  CONSTRAINT fk_chart_usage_stats_dashboard_id FOREIGN KEY (dashboard_id) REFERENCES dashboards(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='图表使用统计表';

-- 插入系统默认模板
INSERT IGNORE INTO chart_templates (name, description, category, chart_type, config, is_system, created_by) VALUES 
('基础折线图', '简单的时间序列折线图', '基础图表', 'line', '{
  "theme": "",
  "colors": ["#1f77b4", "#ff7f0e", "#2ca02c"],
  "animation": true,
  "responsive": true,
  "showLegend": true,
  "showTooltip": true,
  "showGrid": true,
  "xAxis": {"title": "时间"},
  "yAxis": {"title": "数值"}
}', TRUE, 1),

('基础柱状图', '简单的分类柱状图', '基础图表', 'bar', '{
  "theme": "",
  "colors": ["#2c3e50", "#34495e", "#7f8c8d"],
  "animation": true,
  "responsive": true,
  "showLegend": true,
  "showTooltip": true,
  "showGrid": true,
  "xAxis": {"title": "分类"},
  "yAxis": {"title": "数值"}
}', TRUE, 1),

('基础饼图', '简单的比例饼图', '基础图表', 'pie', '{
  "theme": "",
  "colors": ["#e74c3c", "#f39c12", "#f1c40f", "#2ecc71"],
  "animation": true,
  "responsive": true,
  "showLegend": true,
  "showTooltip": true,
  "showPercentage": true,
  "labelPosition": "outside",
  "innerRadius": 0
}', TRUE, 1),

('KPI指标卡', '关键绩效指标展示', '指标图表', 'kpi', '{
  "theme": "",
  "colors": ["#1f77b4"],
  "animation": true,
  "responsive": true,
  "numberFormat": "thousands",
  "fontSize": 36,
  "showTrend": true,
  "comparePeriod": "month"
}', TRUE, 1),

('仪表盘图表', '进度展示仪表盘', '指标图表', 'gauge', '{
  "theme": "",
  "colors": ["#2ecc71", "#f39c12", "#e74c3c"],
  "animation": true,
  "responsive": true,
  "min": 0,
  "max": 100,
  "ticks": 10,
  "needleStyle": "arrow"
}', TRUE, 1);