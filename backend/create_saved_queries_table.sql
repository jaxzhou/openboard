-- 创建saved_queries表，用于存储用户保存的查询
USE openboard;

CREATE TABLE IF NOT EXISTS saved_queries (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    datasource_id INT NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    query_params TEXT,  -- 存储结构化查询参数的JSON字符串
    is_favorite TINYINT(1) DEFAULT 0 NOT NULL,  -- 是否收藏
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (datasource_id) REFERENCES data_sources(id)
);

-- 添加索引
CREATE INDEX idx_saved_queries_user_id ON saved_queries(user_id);
CREATE INDEX idx_saved_queries_datasource_id ON saved_queries(datasource_id);
CREATE INDEX idx_saved_queries_deleted_at ON saved_queries(deleted_at);
CREATE INDEX idx_saved_queries_is_favorite ON saved_queries(is_favorite);
