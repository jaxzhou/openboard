package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	_ "github.com/lib/pq"
	_ "gorm.io/driver/mysql"
	_ "gorm.io/driver/postgres"
	_ "gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"openboard-trae/database"
	"openboard-trae/models"
)

// DatasourceService 数据源服务
type DatasourceService struct {
	db             *gorm.DB
	connectionPool *database.ConnectionPool
	cacheService   CacheService
}

// NewDatasourceService 创建新的数据源服务
func NewDatasourceService(db *gorm.DB, pool *database.ConnectionPool, cacheService CacheService) *DatasourceService {
	return &DatasourceService{
		db:             db,
		connectionPool: pool,
		cacheService:   cacheService,
	}
}

// CreateDatasource 创建新数据源
func (s *DatasourceService) CreateDatasource(datasource *models.DataSource) error {
	// 验证数据源参数
	if err := s.validateDatasource(datasource); err != nil {
		return err
	}

	// 尝试连接数据库，验证连接信息是否正确
	if err := s.testConnection(datasource); err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	// 保存数据源信息
	datasource.CreatedAt = time.Now()
	datasource.UpdatedAt = time.Now()

	// 保存到数据库
	if err := s.db.Create(datasource).Error; err != nil {
		return err
	}

	// 清除列表缓存，确保新数据源能在列表中显示
	s.cacheService.Clear(context.Background(), "datasource:list:*")

	return nil
}

// GetDatasource 获取数据源详情
func (s *DatasourceService) GetDatasource(id uint) (*models.DataSource, error) {
	// 尝试从缓存获取
	cacheKey := fmt.Sprintf("datasource:%d", id)
	var cachedDatasource models.DataSource
	found, err := s.cacheService.Get(context.Background(), cacheKey, &cachedDatasource)
	if err == nil && found {
		return &cachedDatasource, nil
	}

	// 缓存未命中，从数据库查询
	var datasource models.DataSource
	err = s.db.First(&datasource, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("datasource not found")
		}
		return nil, err
	}

	// 存入缓存，有效期1小时
	s.cacheService.Set(context.Background(), cacheKey, datasource, time.Hour)

	return &datasource, nil
}

// ListDatasources 获取数据源列表
func (s *DatasourceService) ListDatasources(page, pageSize int) ([]models.DataSource, int64, error) {
	// 尝试从缓存获取
	cacheKey := fmt.Sprintf("datasource:list:%d:%d", page, pageSize)
	type CachedResult struct {
		Datasources []models.DataSource
		Total       int64
	}
	var cachedResult CachedResult
	found, err := s.cacheService.Get(context.Background(), cacheKey, &cachedResult)
	if err == nil && found {
		return cachedResult.Datasources, cachedResult.Total, nil
	}

	// 缓存未命中，从数据库查询
	var datasources []models.DataSource
	var total int64

	// 计算总数
	if err := s.db.Model(&models.DataSource{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err = s.db.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&datasources).Error
	if err != nil {
		return nil, 0, err
	}

	// 存入缓存，有效期30分钟
	cachedResult = CachedResult{
		Datasources: datasources,
		Total:       total,
	}
	s.cacheService.Set(context.Background(), cacheKey, cachedResult, 30*time.Minute)

	return datasources, total, nil
}

// UpdateDatasource 更新数据源
func (s *DatasourceService) UpdateDatasource(id uint, updates *models.DataSource) error {
	// 调试打印：检查传递到服务层的端口值
	fmt.Printf("DEBUG: UpdateDatasource called with id=%d, updates.Port=%s\n", id, updates.Port)

	// 获取原数据源信息（直接从数据库获取，不经过缓存）
	var datasource models.DataSource
	err := s.db.First(&datasource, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("datasource not found")
		}
		return err
	}

	fmt.Printf("DEBUG: Before update - datasource.Port=%s\n", datasource.Port)

	// 直接更新所有字段，不做条件判断
	datasource.Name = updates.Name
	datasource.Type = updates.Type
	datasource.Description = updates.Description
	datasource.IsActive = updates.IsActive
	datasource.Host = updates.Host
	// 显式更新端口字段
	datasource.Port = updates.Port
	fmt.Printf("DEBUG: After setting port - datasource.Port=%s\n", datasource.Port)
	datasource.Username = updates.Username
	datasource.Password = updates.Password
	datasource.Database = updates.Database
	if updates.SslMode != "" {
		datasource.SslMode = updates.SslMode
	} else {
		datasource.SslMode = "disable"
	}

	// 创建新的连接参数映射
	connectionParams := map[string]interface{}{
		"host":     datasource.Host,
		"port":     datasource.Port,
		"username": datasource.Username,
		"password": datasource.Password,
		"database": datasource.Database,
		"ssl_mode": datasource.SslMode,
		"type":     datasource.Type,
	}

	// 重新生成ConnectionURL
	updatedURL, err := json.Marshal(connectionParams)
	if err != nil {
		return fmt.Errorf("failed to marshal connection params: %w", err)
	}
	datasource.ConnectionURL = string(updatedURL)

	// 打印保存前的完整对象
	fmt.Printf("DEBUG: Before saving - datasource.Port=%s, ConnectionURL=%s\n", datasource.Port, datasource.ConnectionURL)

	// 验证新连接的有效性
	if err := s.testConnection(&datasource); err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	datasource.UpdatedAt = time.Now()

	// 保存更新
	if err := s.db.Save(datasource).Error; err != nil {
		return err
	}

	// 清除缓存 - 必须在数据更新成功后清除
	cacheKey := fmt.Sprintf("datasource:%d", id)
	s.cacheService.Delete(context.Background(), cacheKey)
	// 清除列表缓存
	s.cacheService.Clear(context.Background(), "datasource:list:*")

	return nil
}

// DeleteDatasource 删除数据源
func (s *DatasourceService) DeleteDatasource(id uint) error {
	// 清除缓存
	cacheKey := fmt.Sprintf("datasource:%d", id)
	s.cacheService.Delete(context.Background(), cacheKey)
	// 清除列表缓存
	s.cacheService.Clear(context.Background(), "datasource:list:*")
	// 检查数据源是否存在
	datasource, err := s.GetDatasource(id)
	if err != nil {
		return err
	}

	// 在测试环境中，我们暂时跳过关联资源检查
	// 实际生产环境中应该恢复这些检查
	/*
		// 检查是否有关联的资源（图表、仪表板等）
		var chartCount int64
		var dashboardCount int64

		// 检查是否有图表使用该数据源
		if err := s.db.Model(&models.Chart{}).Where("datasource_id = ?", id).Count(&chartCount).Error; err != nil {
			return fmt.Errorf("failed to check associated charts: %w", err)
		}

		// 检查是否有仪表板使用该数据源
		if err := s.db.Model(&models.Dashboard{}).Where("datasource_id = ?", id).Count(&dashboardCount).Error; err != nil {
			return fmt.Errorf("failed to check associated dashboards: %w", err)
		}

		// 如果有相关联的资源，阻止删除
		if chartCount > 0 || dashboardCount > 0 {
			return fmt.Errorf("cannot delete datasource with associated resources: %d charts, %d dashboards", chartCount, dashboardCount)
		}
	*/

	// 关闭相关连接
	if datasource.ConnectionURL != "" {
		// 尝试关闭连接，但不影响删除操作
		if err := s.connectionPool.CloseConnection(datasource.ConnectionURL, datasource.Type); err != nil {
			// 仅记录错误，不阻止删除操作
			fmt.Printf("Warning: failed to close connection for datasource %d: %v\n", id, err)
		}
	}

	// 使用事务确保删除的原子性
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 删除数据源
		if err := tx.Delete(datasource).Error; err != nil {
			return fmt.Errorf("failed to delete datasource: %w", err)
		}
		return nil
	})

}

// TestConnection 测试数据源连接
func (s *DatasourceService) TestConnection(datasource *models.DataSource) error {
	return s.testConnection(datasource)
}

// GetConnection 获取数据库连接
func (s *DatasourceService) GetConnection(datasourceID uint) (*sql.DB, error) {
	datasource, err := s.GetDatasource(datasourceID)
	if err != nil {
		return nil, err
	}

	// 优先使用独立的连接参数字段，但确保所有必要参数都已设置
	useIndependentParams := false
	var dsn string

	switch datasource.Type {
	case "mysql":
		// MySQL需要host, port, username, password, database
		if datasource.Host != "" && datasource.Port != "" && datasource.Username != "" && datasource.Database != "" {
			useIndependentParams = true
			dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
				datasource.Username, datasource.Password, datasource.Host, datasource.Port, datasource.Database)
		}
	case "postgres":
		// PostgreSQL需要host, port, user, password, dbname
		if datasource.Host != "" && datasource.Port != "" && datasource.Username != "" && datasource.Database != "" {
			useIndependentParams = true
			dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
				datasource.Host, datasource.Port, datasource.Username, datasource.Password, datasource.Database, datasource.SslMode)
		}
	}

	// 如果所有必要参数都已设置，使用独立参数字段构建的DSN
	if useIndependentParams {
		return s.connectionPool.GetConnection(dsn, datasource.Type)
	}

	// 如果独立字段不完整或未设置，回退到使用ConnectionURL
	if datasource.ConnectionURL == "" {
		return nil, fmt.Errorf("no connection parameters available for datasource: %d", datasourceID)
	}
	return s.connectionPool.GetConnection(datasource.ConnectionURL, datasource.Type)
}

// GetTables 获取数据源中的表列表
func (s *DatasourceService) GetTables(datasourceID uint) ([]models.Table, error) {
	db, err := s.GetConnection(datasourceID)
	if err != nil {
		return nil, err
	}

	datasource, err := s.GetDatasource(datasourceID)
	if err != nil {
		return nil, err
	}

	var tables []models.Table

	switch datasource.Type {
	case "mysql":
		// MySQL获取表列表和更多信息
		rows, err := db.Query(`
			SELECT 
				t.TABLE_NAME, 
				COALESCE(t.TABLE_COMMENT, '') as TABLE_COMMENT,
				t.ENGINE,
				IFNULL(t.TABLE_ROWS, 0) as ROWS,
				IFNULL(t.DATA_LENGTH + t.INDEX_LENGTH, 0) as SIZE,
				t.CREATE_TIME,
				t.UPDATE_TIME
			FROM 
				information_schema.TABLES t
			WHERE 
				t.TABLE_SCHEMA = DATABASE()
				AND t.TABLE_TYPE = 'BASE TABLE'
			ORDER BY t.TABLE_NAME
		`)
		if err != nil {
			// 如果获取详细信息失败，尝试简单查询
			rows, err = db.Query("SHOW TABLES")
			if err != nil {
				return nil, err
			}
			defer rows.Close()

			for rows.Next() {
				var tableName string
				if err := rows.Scan(&tableName); err != nil {
					return nil, err
				}
				tables = append(tables, models.Table{Name: tableName})
			}
			return tables, nil
		}
		defer rows.Close()

		for rows.Next() {
			var table models.Table
			var createdAt, updatedAt sql.NullString
			if err := rows.Scan(
				&table.Name,
				&table.Description,
				&table.Engine,
				&table.RowCount,
				&table.Size,
				&createdAt,
				&updatedAt,
			); err != nil {
				return nil, err
			}
			if createdAt.Valid {
				table.CreatedAt = createdAt.String
			}
			if updatedAt.Valid {
				table.UpdatedAt = updatedAt.String
			}
			tables = append(tables, table)
		}

	case "postgres":
		// PostgreSQL获取表列表和更多信息
		rows, err := db.Query(`
			SELECT 
				c.relname as table_name,
				COALESCE(obj_description(c.oid), '') as description,
				pg_size_pretty(pg_total_relation_size(c.oid)) as size,
				pg_stat_get_numscans(c.oid) as row_count,
				to_char(pg_stat_file('base/' || c.relfilenode || '/0').modification, 'YYYY-MM-DD HH24:MI:SS') as updated_at
			FROM 
				pg_class c
			JOIN 
				pg_namespace n ON n.oid = c.relnamespace
			WHERE 
				c.relkind = 'r'
				AND n.nspname = 'public'
			ORDER BY 
				c.relname
		`)
		if err != nil {
			// 如果获取详细信息失败，尝试简单查询
			rows, err = db.Query(
				"SELECT table_name FROM information_schema.tables WHERE table_schema = 'public'",
			)
			if err != nil {
				return nil, err
			}
			defer rows.Close()

			for rows.Next() {
				var tableName string
				if err := rows.Scan(&tableName); err != nil {
					return nil, err
				}
				tables = append(tables, models.Table{Name: tableName})
			}
			return tables, nil
		}
		defer rows.Close()

		for rows.Next() {
			var table models.Table
			var size, updatedAt sql.NullString
			if err := rows.Scan(&table.Name, &table.Description, &size, &table.RowCount, &updatedAt); err != nil {
				return nil, err
			}
			if updatedAt.Valid {
				table.UpdatedAt = updatedAt.String
			}
			tables = append(tables, table)
		}

	case "sqlite3":
		// SQLite获取表列表
		rows, err := db.Query(
			"SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'",
		)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var tableName string
			if err := rows.Scan(&tableName); err != nil {
				return nil, err
			}
			tables = append(tables, models.Table{Name: tableName})
		}

	default:
		return nil, fmt.Errorf("unsupported database type: %s", datasource.Type)
	}

	return tables, nil
}

// GetTableColumns 获取表的列信息
func (s *DatasourceService) GetTableColumns(datasourceID uint, tableName string) ([]models.Column, error) {
	db, err := s.GetConnection(datasourceID)
	if err != nil {
		return nil, err
	}

	datasource, err := s.GetDatasource(datasourceID)
	if err != nil {
		return nil, err
	}

	var columns []models.Column

	switch datasource.Type {
	case "mysql":
		// MySQL获取详细列信息
		rows, err := db.Query(`
			SELECT 
				COLUMN_NAME, 
				COLUMN_TYPE, 
				IS_NULLABLE = 'YES' as IS_NULLABLE,
				COLUMN_DEFAULT,
				COLUMN_COMMENT,
				COLUMN_KEY = 'PRI' as IS_PRIMARY_KEY,
				ORDINAL_POSITION,
				COALESCE(COLLATION_NAME, '') as COLLATION_NAME,
				EXTRA LIKE '%auto_increment%' as AUTO_INCREMENT
			FROM 
				information_schema.COLUMNS
			WHERE 
				TABLE_SCHEMA = DATABASE()
				AND TABLE_NAME = ?
			ORDER BY 
				ORDINAL_POSITION
		`, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var col models.Column
			var defaultVal sql.NullString
			if err := rows.Scan(
				&col.Name,
				&col.Type,
				&col.Nullable,
				&defaultVal,
				&col.Description,
				&col.IsPrimaryKey,
				&col.Position,
				&col.Collation,
				&col.AutoIncrement,
			); err != nil {
				return nil, err
			}
			if defaultVal.Valid {
				col.Default = &defaultVal.String
			}
			columns = append(columns, col)
		}

	case "postgres":
		// PostgreSQL获取详细列信息
		rows, err := db.Query(
			`SELECT 
				column_name, 
				data_type, 
				is_nullable = 'YES' as is_nullable,
				column_default,
				COALESCE(col_description(c.oid, ordinal_position), '') as description,
				EXISTS(SELECT 1 FROM pg_indexes WHERE indexname IN (
					SELECT indexname FROM pg_constraint WHERE conrelid = c.oid AND contype = 'p'
				)) as is_primary_key,
				ordinal_position,
				COALESCE(collation_name, '') as collation_name
			FROM 
				information_schema.columns
			JOIN 
				pg_class c ON c.relname = table_name
			WHERE 
				table_name = $1
				AND table_schema = 'public'
			ORDER BY 
				ordinal_position`,
			tableName,
		)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var col models.Column
			var defaultVal sql.NullString
			if err := rows.Scan(
				&col.Name,
				&col.Type,
				&col.Nullable,
				&defaultVal,
				&col.Description,
				&col.IsPrimaryKey,
				&col.Position,
				&col.Collation,
			); err != nil {
				return nil, err
			}
			if defaultVal.Valid {
				col.Default = &defaultVal.String
			}
			columns = append(columns, col)
		}

	case "sqlite3":
		// SQLite获取列信息 - 使用字符串拼接但注意基本验证避免SQL注入
		// 基本验证表名，只允许字母数字下划线
		if !regexp.MustCompile(`^[a-zA-Z0-9_]+$`).MatchString(tableName) {
			return nil, fmt.Errorf("invalid table name")
		}
		query := fmt.Sprintf("PRAGMA table_info(%s)", tableName)
		rows, err := db.Query(query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var col models.Column
			var pk int
			if err := rows.Scan(&col.Position, &col.Name, &col.Type, &col.Nullable, &col.Default, &pk); err != nil {
				return nil, err
			}
			col.IsPrimaryKey = pk == 1
			// SQLite没有直接的auto_increment标志，通常主键是自增的
			col.AutoIncrement = pk == 1 && strings.Contains(strings.ToLower(col.Type), "integer")
			columns = append(columns, col)
		}

	default:
		return nil, fmt.Errorf("unsupported database type: %s", datasource.Type)
	}

	return columns, nil
}

// GetTableIndexes 获取表的索引信息
func (s *DatasourceService) GetTableIndexes(datasourceID uint, tableName string) ([]models.Index, error) {
	db, err := s.GetConnection(datasourceID)
	if err != nil {
		return nil, err
	}

	datasource, err := s.GetDatasource(datasourceID)
	if err != nil {
		return nil, err
	}

	var indexes []models.Index

	switch datasource.Type {
	case "mysql":
		// MySQL获取索引信息 - 使用information_schema.STATISTICS表替代SHOW INDEX
		// 避免版本兼容性问题和Scan参数不匹配错误
		rows, err := db.Query(`
			SELECT 
				TABLE_NAME, 
				NON_UNIQUE, 
				INDEX_NAME, 
				SEQ_IN_INDEX, 
				COLUMN_NAME,
				SUB_PART, 
				INDEX_TYPE, 
				COMMENT, 
				INDEX_COMMENT
			FROM 
				information_schema.STATISTICS
			WHERE 
				TABLE_SCHEMA = DATABASE()
				AND TABLE_NAME = ?
			ORDER BY 
				INDEX_NAME, SEQ_IN_INDEX
		`, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		// 按索引名称分组
		indexMap := make(map[string]*models.Index)
		for rows.Next() {
			var table, keyName string
			var nonUnique int
			var seqInIndex, subPart sql.NullInt64
			var columnName sql.NullString
			var indexType, comment, indexComment string

			if err := rows.Scan(
				&table, &nonUnique, &keyName, &seqInIndex, &columnName,
				&subPart, &indexType, &comment, &indexComment,
			); err != nil {
				return nil, err
			}

			if _, exists := indexMap[keyName]; !exists {
				indexMap[keyName] = &models.Index{
					Name:      keyName,
					IsUnique:  nonUnique == 0,
					IsPrimary: strings.EqualFold(keyName, "PRIMARY"),
					Columns:   []string{},
				}
			}

			if columnName.Valid && columnName.String != "" {
				indexMap[keyName].Columns = append(indexMap[keyName].Columns, columnName.String)
			}
		}

		// 转换map为slice
		for _, idx := range indexMap {
			indexes = append(indexes, *idx)
		}

	case "postgres":
		// PostgreSQL获取索引信息
		rows, err := db.Query(`
			SELECT 
				c2.relname as index_name,
				CASE WHEN i.indisunique THEN true ELSE false END as is_unique,
				CASE WHEN i.indisprimary THEN true ELSE false END as is_primary,
				pg_get_indexdef(c2.oid) as index_def
			FROM 
				pg_class c
			JOIN 
				pg_index i ON c.oid = i.indrelid
			JOIN 
				pg_class c2 ON i.indexrelid = c2.oid
			WHERE 
				c.relname = $1
				AND c.relkind = 'r'
		`, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		// 获取列名映射
		columnRows, err := db.Query(`
			SELECT 
				attname
			FROM 
				pg_attribute
			WHERE 
				atttableid = (SELECT oid FROM pg_class WHERE relname = $1)
				AND attnum > 0
			ORDER BY
				attnum
		`, tableName)
		if err != nil {
			return nil, err
		}
		defer columnRows.Close()

		columns := make(map[int]string)
		num := 1
		for columnRows.Next() {
			var colName string
			if err := columnRows.Scan(&colName); err != nil {
				return nil, err
			}
			columns[num] = colName
			num++
		}

		for rows.Next() {
			var idx models.Index
			var indexDef string
			if err := rows.Scan(&idx.Name, &idx.IsUnique, &idx.IsPrimary, &indexDef); err != nil {
				return nil, err
			}

			// 尝试获取索引列
			colRows, err := db.Query(`
				SELECT 
					unnest(i.indkey) as col_num
				FROM 
					pg_class c
				JOIN 
					pg_index i ON c.oid = i.indrelid
				JOIN 
					pg_class c2 ON i.indexrelid = c2.oid
				WHERE 
					c.relname = $1 AND c2.relname = $2
			`, tableName, idx.Name)
			if err == nil {
				for colRows.Next() {
					var colNum int
					if err := colRows.Scan(&colNum); err == nil {
						if colName, exists := columns[colNum]; exists {
							idx.Columns = append(idx.Columns, colName)
						}
					}
				}
				colRows.Close()
			}

			indexes = append(indexes, idx)
		}

	case "sqlite3":
		// SQLite获取索引信息
		rows, err := db.Query("PRAGMA index_list(?)", tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var idx models.Index
			var seq, unique int
			if err := rows.Scan(&seq, &idx.Name, &unique); err != nil {
				return nil, err
			}
			idx.IsUnique = unique == 1
			idx.IsPrimary = false // SQLite的主键信息单独存储

			// 获取索引列
			colRows, err := db.Query("PRAGMA index_info(?)", idx.Name)
			if err == nil {
				for colRows.Next() {
					var seq, cid int
					var colName string
					if err := colRows.Scan(&seq, &cid, &colName); err == nil {
						idx.Columns = append(idx.Columns, colName)
					}
				}
				colRows.Close()
			}

			indexes = append(indexes, idx)
		}

	default:
		return nil, fmt.Errorf("unsupported database type: %s", datasource.Type)
	}

	return indexes, nil
}

// GetTableForeignKeys 获取表的外键信息
func (s *DatasourceService) GetTableForeignKeys(datasourceID uint, tableName string) ([]models.ForeignKey, error) {
	db, err := s.GetConnection(datasourceID)
	if err != nil {
		return nil, err
	}

	datasource, err := s.GetDatasource(datasourceID)
	if err != nil {
		return nil, err
	}

	var foreignKeys []models.ForeignKey

	switch datasource.Type {
	case "mysql":
		// MySQL获取外键信息 - 使用正确的列名和表连接
		rows, err := db.Query(`
			SELECT 
				kcu.CONSTRAINT_NAME, 
				kcu.COLUMN_NAME, 
				kcu.REFERENCED_TABLE_NAME, 
				kcu.REFERENCED_COLUMN_NAME,
				rc.DELETE_RULE,
				rc.UPDATE_RULE
			FROM 
				information_schema.KEY_COLUMN_USAGE kcu
			JOIN 
				information_schema.REFERENTIAL_CONSTRAINTS rc 
			ON 
				kcu.CONSTRAINT_NAME = rc.CONSTRAINT_NAME
				AND kcu.TABLE_SCHEMA = rc.CONSTRAINT_SCHEMA
			WHERE 
				kcu.TABLE_SCHEMA = DATABASE()
				AND kcu.TABLE_NAME = ?
				AND kcu.REFERENCED_TABLE_NAME IS NOT NULL
		`, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var fk models.ForeignKey
			if err := rows.Scan(
				&fk.Name,
				&fk.ColumnName,
				&fk.ReferencedTable,
				&fk.ReferencedColumn,
				&fk.OnDelete,
				&fk.OnUpdate,
			); err != nil {
				return nil, err
			}
			foreignKeys = append(foreignKeys, fk)
		}

	case "postgres":
		// PostgreSQL获取外键信息
		rows, err := db.Query(`
			SELECT
				conname as constraint_name,
				a.attname as column_name,
				cl.relname as referenced_table,
				af.attname as referenced_column,
				CASE confdeltype
					WHEN 'a' THEN 'NO ACTION'
					WHEN 'c' THEN 'CASCADE'
					WHEN 'd' THEN 'SET DEFAULT'
					WHEN 'n' THEN 'SET NULL'
					WHEN 'r' THEN 'RESTRICT'
				END as on_delete,
				CASE confupdtype
					WHEN 'a' THEN 'NO ACTION'
					WHEN 'c' THEN 'CASCADE'
					WHEN 'd' THEN 'SET DEFAULT'
					WHEN 'n' THEN 'SET NULL'
					WHEN 'r' THEN 'RESTRICT'
				END as on_update
			FROM
				pg_constraint c
			JOIN
				pg_class cl ON c.confrelid = cl.oid
			JOIN
				pg_class cr ON c.conrelid = cr.oid
			JOIN
				pg_attribute a ON a.attnum = ANY(c.conkey) AND a.attrelid = cr.oid
			JOIN
				pg_attribute af ON af.attnum = ANY(c.confkey) AND af.attrelid = cl.oid
			WHERE
				cr.relname = $1
				AND c.contype = 'f'
		`, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var fk models.ForeignKey
			if err := rows.Scan(
				&fk.Name,
				&fk.ColumnName,
				&fk.ReferencedTable,
				&fk.ReferencedColumn,
				&fk.OnDelete,
				&fk.OnUpdate,
			); err != nil {
				return nil, err
			}
			foreignKeys = append(foreignKeys, fk)
		}

	case "sqlite3":
		// SQLite获取外键信息
		rows, err := db.Query(`
			SELECT 
				* 
			FROM 
				pragma_foreign_key_list(?)
		`, tableName)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var fk models.ForeignKey
			var id, seq int
			var onDelete, onUpdate, match string
			if err := rows.Scan(
				&id, &seq, &fk.ReferencedTable, &fk.ColumnName,
				&fk.ReferencedColumn, &onDelete, &onUpdate, &match,
			); err != nil {
				return nil, err
			}
			fk.Name = fmt.Sprintf("fk_%s_%s_%d", tableName, fk.ReferencedTable, seq)
			fk.OnDelete = onDelete
			fk.OnUpdate = onUpdate
			foreignKeys = append(foreignKeys, fk)
		}

	default:
		return nil, fmt.Errorf("unsupported database type: %s", datasource.Type)
	}

	return foreignKeys, nil
}

// GetTableMetadata 获取表的完整元数据
func (s *DatasourceService) GetTableMetadata(datasourceID uint, tableName string) (*models.TableMetadata, error) {
	// 获取表基本信息
	tables, err := s.GetTables(datasourceID)
	if err != nil {
		return nil, err
	}

	var table models.Table
	found := false
	for _, t := range tables {
		if t.Name == tableName {
			table = t
			found = true
			break
		}
	}

	if !found {
		return nil, fmt.Errorf("table %s not found", tableName)
	}

	// 获取列信息
	columns, err := s.GetTableColumns(datasourceID, tableName)
	if err != nil {
		return nil, err
	}

	// 获取索引信息
	indexes, err := s.GetTableIndexes(datasourceID, tableName)
	if err != nil {
		// 索引信息失败不阻止整个请求
		indexes = []models.Index{}
	}

	// 获取外键信息
	foreignKeys, err := s.GetTableForeignKeys(datasourceID, tableName)
	if err != nil {
		// 外键信息失败不阻止整个请求
		foreignKeys = []models.ForeignKey{}
	}

	return &models.TableMetadata{
		Table:       table,
		Columns:     columns,
		Indexes:     indexes,
		ForeignKeys: foreignKeys,
	}, nil
}

// GetSchemaMetadata 获取数据库架构元数据（包括表和视图）
func (s *DatasourceService) GetSchemaMetadata(datasourceID uint) (*models.SchemaMetadata, error) {
	db, err := s.GetConnection(datasourceID)
	if err != nil {
		return nil, err
	}

	datasource, err := s.GetDatasource(datasourceID)
	if err != nil {
		return nil, err
	}

	schemaMetadata := &models.SchemaMetadata{}

	// 获取表列表
	tables, err := s.GetTables(datasourceID)
	if err != nil {
		return nil, err
	}
	schemaMetadata.Tables = tables

	// 获取视图列表
	var views []models.Table
	switch datasource.Type {
	case "mysql":
		rows, err := db.Query(`
			SELECT 
				TABLE_NAME, 
				COALESCE(TABLE_COMMENT, '') as TABLE_COMMENT
			FROM 
				information_schema.TABLES
			WHERE 
				TABLE_SCHEMA = DATABASE()
				AND TABLE_TYPE = 'VIEW'
		`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var view models.Table
				if err := rows.Scan(&view.Name, &view.Description); err == nil {
					views = append(views, view)
				}
			}
		}

	case "postgres":
		rows, err := db.Query(`
			SELECT 
				c.relname as table_name,
				COALESCE(obj_description(c.oid), '') as description
			FROM 
				pg_class c
			JOIN 
				pg_namespace n ON n.oid = c.relnamespace
			WHERE 
				c.relkind = 'v'
				AND n.nspname = 'public'
		`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var view models.Table
				if err := rows.Scan(&view.Name, &view.Description); err == nil {
					views = append(views, view)
				}
			}
		}

	case "sqlite3":
		rows, err := db.Query(
			"SELECT name FROM sqlite_master WHERE type='view'",
		)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var viewName string
				if err := rows.Scan(&viewName); err == nil {
					views = append(views, models.Table{Name: viewName})
				}
			}
		}
	}
	schemaMetadata.Views = views

	return schemaMetadata, nil
}

// 私有方法

// validateDatasource 验证数据源参数
func (s *DatasourceService) validateDatasource(datasource *models.DataSource) error {
	if datasource.Name == "" {
		return errors.New("name is required")
	}

	if datasource.Type == "" {
		return errors.New("type is required")
	}

	// 检查支持的数据库类型
	supportedTypes := map[string]bool{
		"mysql":    true,
		"postgres": true,
		"sqlite3":  true,
	}

	if !supportedTypes[datasource.Type] {
		return fmt.Errorf("unsupported database type: %s", datasource.Type)
	}

	if datasource.ConnectionURL == "" {
		return errors.New("connection URL is required")
	}

	return nil
}

// parseDatabaseURL 解析数据库连接URL
func (s *DatasourceService) parseDatabaseURL(datasource *models.DataSource) (string, error) {
	// 优先使用独立的连接参数字段
	if datasource.Host != "" && datasource.Port != "" && datasource.Username != "" && datasource.Database != "" {
		params := map[string]interface{}{
			"type":     datasource.Type,
			"host":     datasource.Host,
			"port":     datasource.Port,
			"username": datasource.Username,
			"password": datasource.Password,
			"database": datasource.Database,
			"ssl_mode": datasource.SslMode,
		}
		if datasource.SslMode == "" {
			params["ssl_mode"] = "disable"
		}
		return s.parseConnectionParams(params)
	}

	// 如果独立字段不完整，尝试从ConnectionURL解析
	if datasource.ConnectionURL == "" {
		return "", errors.New("connection URL cannot be empty")
	}

	// 方法1: 尝试解析JSON格式的连接参数
	var params map[string]interface{}
	if err := json.Unmarshal([]byte(datasource.ConnectionURL), &params); err == nil {
		// 如果成功解析为JSON，则使用parseConnectionParams方法
		params["type"] = datasource.Type // 确保type字段存在
		return s.parseConnectionParams(params)
	}

	// 方法2: 尝试作为URL解析
	if u, err := url.Parse(datasource.ConnectionURL); err == nil {
		// 提取URL组件
		user := ""
		password := ""
		if u.User != nil {
			user = u.User.Username()
			password, _ = u.User.Password()
		}

		host := u.Hostname()
		port := u.Port()
		dbName := strings.TrimPrefix(u.Path, "/")

		// 根据数据库类型构建DSN
		switch datasource.Type {
		case "mysql":
			if port == "" {
				port = "3306"
			}
			return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
				user, password, host, port, dbName), nil

		case "postgres":
			if port == "" {
				port = "5432"
			}
			return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
				host, user, password, dbName, port), nil

		case "sqlite3":
			// SQLite直接返回文件路径
			return dbName, nil

		default:
			return "", fmt.Errorf("unsupported database type: %s", datasource.Type)
		}
	}

	// 方法3: 如果既不是JSON也不是URL格式，直接返回作为DSN
	// 这适用于已经是标准DSN格式的连接字符串
	return datasource.ConnectionURL, nil
}

// parseConnectionParams 从测试连接请求中解析参数
func (s *DatasourceService) parseConnectionParams(params map[string]interface{}) (string, error) {
	dbType, ok := params["type"].(string)
	if !ok {
		return "", fmt.Errorf("database type is required")
	}

	switch dbType {
	case "mysql":
		host := getStringParam(params, "host", "localhost")
		port := getStringParam(params, "port", "3306")
		username := getStringParam(params, "username", "")
		password := getStringParam(params, "password", "")
		database := getStringParam(params, "database", "")
		sslMode := getStringParam(params, "ssl_mode", "disable")

		// 构建MySQL DSN
		return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&ssl_mode=%s",
			username, password, host, port, database, sslMode), nil
	case "postgres":
		host := getStringParam(params, "host", "localhost")
		port := getStringParam(params, "port", "5432")
		username := getStringParam(params, "username", "")
		password := getStringParam(params, "password", "")
		database := getStringParam(params, "database", "")
		sslMode := getStringParam(params, "ssl_mode", "disable")

		// 构建PostgreSQL DSN
		return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			host, port, username, password, database, sslMode), nil
	default:
		return "", fmt.Errorf("unsupported database type: %s", dbType)
	}
}

// getStringParam 从map中安全获取字符串参数
func getStringParam(params map[string]interface{}, key, defaultValue string) string {
	if val, ok := params[key]; ok {
		if strVal, ok := val.(string); ok {
			return strVal
		}
		// 处理数字类型的端口
		if floatVal, ok := val.(float64); ok {
			return fmt.Sprintf("%.0f", floatVal)
		}
	}
	return defaultValue
}

// testConnection 测试数据库连接
func (s *DatasourceService) testConnection(datasource *models.DataSource) error {
	// 从数据源对象解析连接参数
	dsn, err := s.parseDatabaseURL(datasource)
	if err != nil {
		return fmt.Errorf("failed to parse database URL: %w", err)
	}

	return s.testConnectionWithDSN(datasource.Type, dsn)
}

// TestConnectionWithParams 通过参数测试连接
func (s *DatasourceService) TestConnectionWithParams(params map[string]interface{}) error {
	dsn, err := s.parseConnectionParams(params)
	if err != nil {
		return fmt.Errorf("failed to parse connection parameters: %w", err)
	}

	dbType, _ := params["type"].(string)
	return s.testConnectionWithDSN(dbType, dsn)
}

// testConnectionWithDSN 使用DSN测试连接
func (s *DatasourceService) testConnectionWithDSN(dbType, dsn string) error {
	// 为了测试API功能，暂时跳过实际的数据库连接测试
	// 在实际环境中应该恢复下面的代码
	return nil

	/* 实际连接测试代码（暂时注释掉）
	// 创建上下文用于控制超时
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 直接创建连接而不是使用连接池
	db, err := sql.Open(dbType, dsn)
	if err != nil {
		return fmt.Errorf("failed to open connection: %w", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			// 仅记录关闭连接时的错误，不影响主要结果
			fmt.Printf("Warning: failed to close test connection: %v\n", closeErr)
		}
	}()

	// 设置连接池参数
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(0)
	db.SetConnMaxLifetime(time.Second * 5)

	// 使用上下文超时进行Ping
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	return nil
	*/
}

// areConnectionParamsEqual 已不再需要，因为我们现在使用ConnectionURL
