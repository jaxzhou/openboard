-- 创建query_configs表，用于存储与saved_query关联的查询配置
CREATE TABLE IF NOT EXISTS `query_configs` (
  `id` int NOT NULL AUTO_INCREMENT,
  `saved_query_id` int NOT NULL,
  `query_params` text,
  `is_favorite` tinyint(1) NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_saved_query_id` (`saved_query_id`),
  KEY `idx_is_favorite` (`is_favorite`),
  CONSTRAINT `fk_query_configs_saved_query` FOREIGN KEY (`saved_query_id`) REFERENCES `saved_queries` (`id`) ON DELETE CASCADE
);
