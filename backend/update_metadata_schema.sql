-- 创建数据源表信息表
CREATE TABLE IF NOT EXISTS `datasource_tables` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `datasource_id` INT NOT NULL,
  `name` varchar(255) NOT NULL,
  `schema` varchar(255) DEFAULT NULL,
  `description` text,
  `engine` varchar(50) DEFAULT NULL,
  `row_count` bigint DEFAULT 0,
  `size` bigint DEFAULT 0,
  `is_view` tinyint(1) DEFAULT 0,
  `last_scanned_at` datetime DEFAULT NULL,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_datasource_tables_datasource_id` (`datasource_id`),
  KEY `idx_datasource_tables_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建数据源列信息表
CREATE TABLE IF NOT EXISTS `datasource_columns` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `datasource_id` INT NOT NULL,
  `table_id` bigint unsigned NOT NULL,
  `name` varchar(255) NOT NULL,
  `type` varchar(100) NOT NULL,
  `nullable` tinyint(1) DEFAULT 1,
  `default` text,
  `description` text,
  `is_primary_key` tinyint(1) DEFAULT 0,
  `position` int DEFAULT 0,
  `collation` varchar(50) DEFAULT NULL,
  `auto_increment` tinyint(1) DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_datasource_columns_datasource_id` (`datasource_id`),
  KEY `idx_datasource_columns_table_id` (`table_id`),
  KEY `idx_datasource_columns_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建元数据扫描任务表
CREATE TABLE IF NOT EXISTS `metadata_scan_tasks` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `datasource_id` INT NOT NULL,
  `status` varchar(50) DEFAULT 'pending',
  `error_message` text,
  `total_tables` int DEFAULT 0,
  `scanned_tables` int DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `completed_at` datetime DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_metadata_scan_tasks_datasource_id` (`datasource_id`),
  KEY `idx_metadata_scan_tasks_status` (`status`),
  KEY `idx_metadata_scan_tasks_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 先修改现有表的列类型以匹配外键约束
ALTER TABLE `datasource_tables` MODIFY COLUMN `datasource_id` INT NOT NULL;
ALTER TABLE `datasource_columns` MODIFY COLUMN `datasource_id` INT NOT NULL;
ALTER TABLE `metadata_scan_tasks` MODIFY COLUMN `datasource_id` INT NOT NULL;

-- 为现有的数据源添加外键约束（如果需要）
ALTER TABLE `datasource_tables` ADD CONSTRAINT `fk_datasource_tables_datasource_id` FOREIGN KEY (`datasource_id`) REFERENCES `data_sources` (`id`) ON DELETE CASCADE;
ALTER TABLE `datasource_columns` ADD CONSTRAINT `fk_datasource_columns_datasource_id` FOREIGN KEY (`datasource_id`) REFERENCES `data_sources` (`id`) ON DELETE CASCADE;
ALTER TABLE `datasource_columns` ADD CONSTRAINT `fk_datasource_columns_table_id` FOREIGN KEY (`table_id`) REFERENCES `datasource_tables` (`id`) ON DELETE CASCADE;
ALTER TABLE `metadata_scan_tasks` ADD CONSTRAINT `fk_metadata_scan_tasks_datasource_id` FOREIGN KEY (`datasource_id`) REFERENCES `data_sources` (`id`) ON DELETE CASCADE;
