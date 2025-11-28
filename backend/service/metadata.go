package service

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"openboard-backend/database"
	"openboard-backend/model"
	"strconv"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/net/context"
)

// MetadataService 元数据服务
type MetadataService struct{}

// NewMetadataService 创建元数据服务实例
func NewMetadataService() *MetadataService {
	return &MetadataService{}
}

// ScanMetadata 扫描数据源元数据
func (s *MetadataService) ScanMetadata(req model.ScanMetadataRequest) model.ScanMetadataResponse {
	// 获取数据源信息
	ds, err := s.getDataSourceByID(req.DataSourceID)
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("获取数据源失败: %v", err),
		}
	}

	// 先清除该数据源的旧元数据
	err = s.clearMetadata(req.DataSourceID)
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("清除旧元数据失败: %v", err),
		}
	}

	// 使用工厂模式创建对应的数据库实例
	factory := &DatabaseFactory{}
	database := factory.CreateDatabase(ds.Type)
	if database == nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("暂不支持该数据库类型的元数据扫描: %s", ds.Type),
		}
	}

	return database.ScanMetadata(ds)
}

// GetMetadataByID 根据ID获取元数据
func (s *MetadataService) GetMetadataByID(id int64) (model.Metadata, error) {
	var metadata model.Metadata
	var parentID sql.NullInt64
	err := database.DB.QueryRow(
		"SELECT id, data_source_id, `type`, `name`, `schema`, parent_id, properties, description, created_at, updated_at FROM metadata WHERE id = ?",
		id,
	).Scan(&metadata.ID, &metadata.DataSourceID, &metadata.Type, &metadata.Name, &metadata.Schema, &parentID, &metadata.Properties, &metadata.Description, &metadata.CreatedAt, &metadata.UpdatedAt)

	if parentID.Valid {
		metadata.ParentID = &parentID.Int64
	}

	return metadata, err
}

// GetDataSourceByID 根据ID获取数据源
func (s *MetadataService) GetDataSourceByID(id int64) (model.DataSource, error) {
	var ds model.DataSource
	var description sql.NullString
	var isActive sql.NullBool
	var createdBy sql.NullInt64
	var createdAt, updatedAt sql.NullTime

	err := database.DB.QueryRow(
		"SELECT id, name, type, host, port, username, password, db_name, description, is_active, created_by, created_at, updated_at FROM data_sources WHERE id = ?",
		id,
	).Scan(&ds.ID, &ds.Name, &ds.Type, &ds.Host, &ds.Port, &ds.Username, &ds.Password, &ds.DbName,
		&description, &isActive, &createdBy, &createdAt, &updatedAt)

	if description.Valid {
		ds.Description = description.String
	}
	if isActive.Valid {
		ds.IsActive = isActive.Bool
	}
	if createdBy.Valid {
		ds.CreatedBy = createdBy.Int64
	}
	if createdAt.Valid {
		ds.CreatedAt = createdAt.Time
	}
	if updatedAt.Valid {
		ds.UpdatedAt = updatedAt.Time
	}

	return ds, err
}

// getDataSourceByID 根据ID获取数据源
func (s *MetadataService) getDataSourceByID(id int64) (model.DataSource, error) {
	return s.GetDataSourceByID(id)
}

// clearMetadata 清除指定数据源的元数据
func (s *MetadataService) clearMetadata(dataSourceID int64) error {
	// 清除列信息
	_, err := database.DB.Exec(
		"DELETE FROM metadata_columns WHERE data_source_id = ?",
		dataSourceID,
	)
	if err != nil {
		return err
	}

	// 清除元数据信息
	_, err = database.DB.Exec(
		"DELETE FROM metadata WHERE data_source_id = ?",
		dataSourceID,
	)
	return err
}

// saveMetadata 保存元数据并返回ID
func (s *MetadataService) saveMetadata(metadata model.Metadata) (int64, error) {
	result, err := database.DB.Exec(
		"INSERT INTO metadata (data_source_id, type, name, `schema`, parent_id, properties, description) VALUES (?, ?, ?, ?, ?, ?, ?)",
		metadata.DataSourceID, metadata.Type, metadata.Name, metadata.Schema, metadata.ParentID, metadata.Properties, metadata.Description,
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

// saveColumnMetadata 保存列信息到专门的列信息表
func (s *MetadataService) saveColumnMetadata(tableID, dataSourceID int64, column model.ColumnInfo) error {
	_, err := database.DB.Exec(
		`INSERT INTO metadata_columns 
		(table_id, data_source_id, name, data_type, data_length, data_precision, data_scale, 
		 is_nullable, is_primary_key, is_unique, is_auto_increment, default_value, column_comment, ordinal_position) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		tableID, dataSourceID, column.Name, column.DataType, column.DataLength, column.DataPrecision,
		column.DataScale, column.IsNullable, column.IsPrimaryKey, column.IsUnique, column.IsAutoIncrement,
		column.DefaultValue, column.Description, column.OrdinalPosition,
	)
	return err
}

// scanTablesAndViewsForMySQL MySQL专用的表和视图扫描
func (s *MetadataService) scanTablesAndViewsForMySQL(db *sql.DB, dataSourceID int64, schema string) (int, error) {
	return s.scanTablesAndViewsGeneric(db, dataSourceID, schema, "mysql")
}

// scanTablesAndViewsForPostgreSQL PostgreSQL专用的表和视图扫描
func (s *MetadataService) scanTablesAndViewsForPostgreSQL(db *sql.DB, dataSourceID int64, schema string) (int, error) {
	return s.scanTablesAndViewsGeneric(db, dataSourceID, schema, "postgres")
}

// scanTablesAndViewsForSQLite SQLite专用的表和视图扫描
func (s *MetadataService) scanTablesAndViewsForSQLite(db *sql.DB, dataSourceID int64, schema string) (int, error) {
	return s.scanTablesAndViewsGeneric(db, dataSourceID, schema, "sqlite")
}

// scanTablesAndViewsForSQLServer SQL Server专用的表和视图扫描
func (s *MetadataService) scanTablesAndViewsForSQLServer(db *sql.DB, dataSourceID int64, schema string) (int, error) {
	return s.scanTablesAndViewsGeneric(db, dataSourceID, schema, "sqlserver")
}

// scanTablesAndViewsForOracle Oracle专用的表和视图扫描
func (s *MetadataService) scanTablesAndViewsForOracle(db *sql.DB, dataSourceID int64, schema string) (int, error) {
	return s.scanTablesAndViewsGeneric(db, dataSourceID, schema, "oracle")
}

// scanTablesAndViewsGeneric 通用的表和视图扫描实现
func (s *MetadataService) scanTablesAndViewsGeneric(db *sql.DB, dataSourceID int64, schema, dbType string) (int, error) {
	count := 0

	// 根据数据库类型选择合适的查询
	var tables []model.TableInfo
	var err error

	switch dbType {
	case "mysql":
		tables, err = s.getMySQLTables(db, schema)
	case "postgres":
		tables, err = s.getPostgreSQLTables(db, schema)
	case "sqlite":
		tables, err = s.getSQLiteTables(db)
	case "sqlserver":
		tables, err = s.getSQLServerTables(db)
	case "oracle":
		tables, err = s.getOracleTables(db)
	default:
		return 0, fmt.Errorf("不支持的数据库类型: %s", dbType)
	}

	if err != nil {
		return 0, err
	}

	for _, table := range tables {
		// 获取表的列信息
		columns, err := s.getColumnsForDB(db, schema, table.Name, dbType)
		if err != nil {
			log.Printf("获取表 %s 的列信息失败: %v", table.Name, err)
			// 跳过这个表，继续处理其他表
			continue
		}
		log.Printf("获取表 %s 的列信息成功: %v", table.Name, columns)

		// 确定元数据类型
		metadataType := model.MetadataTypeTable
		if table.Type == "view" {
			metadataType = model.MetadataTypeView
		}

		// 构建表属性（不包含详细列信息，只包含统计信息）
		tableProperties := model.TableProperties{
			RowCount:    table.RowCount,
			ColumnCount: len(columns),
			Columns:     []model.ColumnInfo{}, // 空的列信息，详细列信息单独存储
		}

		propertiesJSON, err := json.Marshal(tableProperties)
		if err != nil {
			log.Printf("序列化表属性失败: %v", err)
			continue
		}

		// 保存表/视图信息
		tableMetadataID, err := s.saveMetadata(model.Metadata{
			DataSourceID: dataSourceID,
			Type:         metadataType,
			Name:         table.Name,
			Schema:       table.Schema,
			Properties:   string(propertiesJSON),
			Description:  table.Description,
		})
		if err != nil {
			log.Printf("保存表元数据失败: %v", err)
			continue
		}
		count++

		// 保存每个列的详细信息到专门的列信息表
		for _, column := range columns {
			err = s.saveColumnMetadata(tableMetadataID, dataSourceID, column)
			if err != nil {
				log.Printf("保存列信息失败: %v", err)
				continue
			}
			count++
		}
	}

	return count, nil
}

// getMySQLTables 获取MySQL的表和视图
func (s *MetadataService) getMySQLTables(db *sql.DB, schema string) ([]model.TableInfo, error) {
	query := `
		SELECT 
			TABLE_NAME,
			TABLE_TYPE,
			TABLE_COMMENT
		FROM information_schema.TABLES 
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_TYPE IN ('BASE TABLE', 'VIEW')
	`
	return s.executeTableQuery(db, query, schema)
}

// getPostgreSQLTables 获取PostgreSQL的表和视图
func (s *MetadataService) getPostgreSQLTables(db *sql.DB, schema string) ([]model.TableInfo, error) {
	query := `
		SELECT 
			table_name,
			table_type,
			'' as table_comment
		FROM information_schema.tables 
		WHERE table_schema = $1 AND table_type IN ('BASE TABLE', 'VIEW')
	`
	return s.executeTableQuery(db, query, schema)
}

// getSQLiteTables 获取SQLite的表和视图
func (s *MetadataService) getSQLiteTables(db *sql.DB) ([]model.TableInfo, error) {
	query := `
		SELECT name, type, '' as table_comment 
		FROM sqlite_master 
		WHERE type IN ('table', 'view') 
		AND name NOT LIKE 'sqlite_%'
	`
	return s.executeTableQuery(db, query, "")
}

// getSQLServerTables 获取SQL Server的表和视图
func (s *MetadataService) getSQLServerTables(db *sql.DB) ([]model.TableInfo, error) {
	query := `
		SELECT 
			TABLE_NAME,
			TABLE_TYPE,
			'' as table_comment
		FROM INFORMATION_SCHEMA.TABLES 
		WHERE TABLE_TYPE IN ('BASE TABLE', 'VIEW')
	`
	return s.executeTableQuery(db, query, "")
}

// getOracleTables 获取Oracle的表和视图
func (s *MetadataService) getOracleTables(db *sql.DB) ([]model.TableInfo, error) {
	query := `
		SELECT TABLE_NAME, 'TABLE' as TABLE_TYPE, '' as table_comment 
		FROM USER_TABLES
		UNION ALL
		SELECT VIEW_NAME, 'VIEW' as TABLE_TYPE, '' as table_comment 
		FROM USER_VIEWS
	`
	return s.executeTableQuery(db, query, "")
}

// executeTableQuery 执行表查询的通用方法
func (s *MetadataService) executeTableQuery(db *sql.DB, query, schema string) ([]model.TableInfo, error) {
	var tables []model.TableInfo

	var rows *sql.Rows
	var err error

	if schema != "" {
		rows, err = db.Query(query, schema)
	} else {
		rows, err = db.Query(query)
	}

	if err != nil {
		return nil, fmt.Errorf("执行表查询失败: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var table model.TableInfo
		var tableName, tableType, description string

		err := rows.Scan(&tableName, &tableType, &description)
		if err != nil {
			log.Printf("扫描表信息失败: %v", err)
			continue
		}

		table.Name = tableName
		if strings.ToLower(tableType) == "view" {
			table.Type = "view"
		} else {
			table.Type = "table"
		}
		table.Schema = schema
		table.Description = description

		tables = append(tables, table)
	}

	return tables, nil
}

// getColumnsForDB 根据数据库类型获取列信息
func (s *MetadataService) getColumnsForDB(db *sql.DB, schema, tableName, dbType string) ([]model.ColumnInfo, error) {
	var query string
	var args []interface{}

	switch dbType {
	case "mysql":
		query = `
			SELECT 
				c.column_name,
				c.column_type,
				c.data_type,
				c.CHARACTER_MAXIMUM_LENGTH,
				c.NUMERIC_PRECISION,
				c.NUMERIC_SCALE,
				c.is_nullable,
				c.column_default,
				c.column_comment,
				c.ordinal_position,
				c.COLUMN_KEY = 'PRI' as is_primary_key,
				c.EXTRA like '%auto_increment%' as is_auto_increment,
				EXISTS (
					SELECT 1 FROM information_schema.KEY_COLUMN_USAGE kcu 
					INNER JOIN information_schema.TABLE_CONSTRAINTS tc 
					ON kcu.CONSTRAINT_NAME = tc.CONSTRAINT_NAME 
					WHERE kcu.TABLE_SCHEMA = c.TABLE_SCHEMA 
					AND kcu.TABLE_NAME = c.TABLE_NAME 
					AND kcu.COLUMN_NAME = c.COLUMN_NAME 
					AND tc.CONSTRAINT_TYPE = 'UNIQUE'
				) as is_unique
			FROM information_schema.columns c
			WHERE c.table_schema = DATABASE() AND c.table_name = ?
			ORDER BY c.ordinal_position
		`
		args = []interface{}{tableName}
	case "postgres":
		query = `
			SELECT 
				c.column_name,
				c.data_type,
				c.udt_name,
				c.character_maximum_length,
				c.numeric_precision,
				c.numeric_scale,
				c.is_nullable,
				c.column_default,
				'' as column_comment,
				c.ordinal_position,
				EXISTS (
					SELECT 1 FROM information_schema.table_constraints tc 
					JOIN information_schema.key_column_usage kcu 
					ON tc.constraint_name = kcu.constraint_name 
					WHERE tc.table_schema = c.table_schema 
					AND tc.table_name = c.table_name 
					AND kcu.column_name = c.column_name 
					AND tc.constraint_type = 'PRIMARY KEY'
				) as is_primary_key,
				EXISTS (
					SELECT 1 FROM information_schema.table_constraints tc 
					JOIN information_schema.key_column_usage kcu 
					ON tc.constraint_name = kcu.constraint_name 
					WHERE tc.table_schema = c.table_schema 
					AND tc.table_name = c.table_name 
					AND kcu.column_name = c.column_name 
					AND tc.constraint_type = 'UNIQUE'
				) as is_unique,
				COALESCE(c.column_default ~ 'nextval', false) as is_auto_increment
			FROM information_schema.columns c
			WHERE c.table_schema = $1 AND c.table_name = $2
			ORDER BY c.ordinal_position
		`
		args = []interface{}{schema, tableName}
	case "sqlite":
		query = `PRAGMA table_info(?)`
		args = []interface{}{tableName}
	case "sqlserver":
		query = `
			SELECT 
				c.name AS column_name,
				t.name + CASE WHEN c.max_length = -1 THEN '(MAX)' ELSE '(' + CAST(c.max_length AS VARCHAR) + ')' END AS column_type,
				t.name AS data_type,
				CASE WHEN c.max_length = -1 THEN NULL ELSE c.max_length END AS character_maximum_length,
				c.precision AS numeric_precision,
				c.scale AS numeric_scale,
				c.is_nullable,
				ISNULL(d.definition, '') AS column_default,
				ISNULL(p.value, '') AS column_comment,
				c.column_id AS ordinal_position,
				ISNULL(pk.is_primary_key, 0) AS is_primary_key,
				ISNULL(c.is_identity, 0) AS is_auto_increment
			FROM sys.columns c
			INNER JOIN sys.types t ON c.user_type_id = t.user_type_id
			LEFT JOIN sys.default_constraints d ON c.default_object_id = d.object_id
			LEFT JOIN sys.extended_properties p ON p.major_id = c.object_id AND p.minor_id = c.column_id AND p.name = 'MS_Description'
			LEFT JOIN (
				SELECT ikc.column_id, 1 as is_primary_key
				FROM sys.indexes i
				INNER JOIN sys.index_columns ikc ON i.object_id = ikc.object_id AND i.index_id = ikc.index_id
				WHERE i.object_id = OBJECT_ID(?) AND i.is_primary_key = 1
			) pk ON c.column_id = pk.column_id
			WHERE c.object_id = OBJECT_ID(?)
			ORDER BY c.column_id
		`
		args = []interface{}{tableName, tableName}
	case "oracle":
		query = `
			SELECT 
				column_name,
				data_type || CASE 
					WHEN data_type IN ('VARCHAR2', 'CHAR') AND data_length IS NOT NULL THEN '(' || data_length || ')'
					WHEN data_type IN ('NUMBER') AND data_precision IS NOT NULL AND data_scale IS NOT NULL AND data_scale > 0 THEN '(' || data_precision || ',' || data_scale || ')'
					WHEN data_type IN ('NUMBER') AND data_precision IS NOT NULL THEN '(' || data_precision || ')'
					ELSE ''
				END as column_type,
				data_type,
				data_length as character_maximum_length,
				data_precision as numeric_precision,
				data_scale as numeric_scale,
				nullable,
				data_default,
				'' as column_comment,
				column_id as ordinal_position
			FROM user_tab_columns 
			WHERE table_name = ?
			ORDER BY column_id
		`
		args = []interface{}{strings.ToUpper(tableName)}
	default:
		return nil, fmt.Errorf("不支持的数据库类型: %s", dbType)
	}

	return s.executeColumnQuery(db, query, args, dbType, tableName)
}

// executeColumnQuery 执行列查询的通用方法
func (s *MetadataService) executeColumnQuery(db *sql.DB, query string, args []interface{}, dbType string, tableName string) ([]model.ColumnInfo, error) {
	var columns []model.ColumnInfo

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("执行列查询失败: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var column model.ColumnInfo
		var columnName, columnType, dataType, isNullableStr, description string
		var defaultValue sql.NullString
		var dataLength, dataPrecision, dataScale sql.NullInt64
		var ordinalPosition int
		var isPrimaryKey, isAutoIncrement bool

		if dbType == "sqlite" {
			// SQLite的PRAGMA table_info返回不同的列结构
			var cid int
			var pk int
			var notNull int
			err := rows.Scan(&cid, &columnName, &dataType, &notNull, &defaultValue, &pk)
			if err != nil {
				log.Printf("扫描SQLite列信息失败: %v", err)
				continue
			}
			column.IsPrimaryKey = (pk > 0)
			column.IsNullable = (notNull == 0)
			column.OrdinalPosition = cid
			// 解析数据类型和长度
			column.DataType, column.DataLength = s.parseDataTypeAndLength(dataType)

			// 检查唯一性约束
			column.IsUnique = s.checkSQLiteUniqueConstraint(db, tableName, columnName)
		} else if dbType == "mysql" {
			var isUnique bool
			err := rows.Scan(&columnName, &columnType, &dataType, &dataLength, &dataPrecision,
				&dataScale, &isNullableStr, &defaultValue, &description, &ordinalPosition,
				&isPrimaryKey, &isAutoIncrement, &isUnique)
			if err != nil {
				log.Printf("扫描MySQL列信息失败: %v", err)
				continue
			}
			column.DataType = dataType
			if dataLength.Valid {
				column.DataLength = new(int)
				*column.DataLength = int(dataLength.Int64)
			}
			if dataPrecision.Valid {
				column.DataPrecision = new(int)
				*column.DataPrecision = int(dataPrecision.Int64)
			}
			if dataScale.Valid {
				column.DataScale = new(int)
				*column.DataScale = int(dataScale.Int64)
			}
			column.IsPrimaryKey = isPrimaryKey
			column.IsAutoIncrement = isAutoIncrement
			column.IsUnique = isUnique
			column.OrdinalPosition = ordinalPosition
		} else if dbType == "postgres" {
			var isUnique bool
			err := rows.Scan(&columnName, &columnType, &dataType, &dataLength, &dataPrecision,
				&dataScale, &isNullableStr, &defaultValue, &description, &ordinalPosition,
				&isPrimaryKey, &isUnique, &isAutoIncrement)
			if err != nil {
				log.Printf("扫描PostgreSQL列信息失败: %v", err)
				continue
			}
			column.DataType = dataType
			if dataLength.Valid {
				column.DataLength = new(int)
				*column.DataLength = int(dataLength.Int64)
			}
			if dataPrecision.Valid {
				column.DataPrecision = new(int)
				*column.DataPrecision = int(dataPrecision.Int64)
			}
			if dataScale.Valid {
				column.DataScale = new(int)
				*column.DataScale = int(dataScale.Int64)
			}
			column.IsPrimaryKey = isPrimaryKey
			column.IsAutoIncrement = isAutoIncrement
			column.IsUnique = isUnique
			column.OrdinalPosition = ordinalPosition
		} else {
			err := rows.Scan(&columnName, &columnType, &dataType, &dataLength, &dataPrecision,
				&dataScale, &isNullableStr, &defaultValue, &description, &ordinalPosition)
			if err != nil {
				log.Printf("扫描列信息失败: %v", err)
				continue
			}
			column.DataType = dataType
			if dataLength.Valid {
				column.DataLength = new(int)
				*column.DataLength = int(dataLength.Int64)
			}
			if dataPrecision.Valid {
				column.DataPrecision = new(int)
				*column.DataPrecision = int(dataPrecision.Int64)
			}
			if dataScale.Valid {
				column.DataScale = new(int)
				*column.DataScale = int(dataScale.Int64)
			}
			column.OrdinalPosition = ordinalPosition
		}

		column.Name = columnName
		column.IsNullable = strings.ToUpper(isNullableStr) == "YES" || isNullableStr == "1"
		if defaultValue.Valid {
			column.DefaultValue = defaultValue.String
		} else {
			column.DefaultValue = ""
		}
		column.Description = description

		// 检查唯一性约束（简化处理）
		column.IsUnique = strings.Contains(strings.ToLower(columnName), "unique") ||
			strings.Contains(strings.ToLower(description), "unique")

		columns = append(columns, column)
	}

	return columns, nil
}

// checkSQLiteUniqueConstraint 检查SQLite列的唯一性约束
func (s *MetadataService) checkSQLiteUniqueConstraint(db *sql.DB, tableName, columnName string) bool {
	// 查询表的唯一索引信息
	query := `PRAGMA index_list(?)`
	rows, err := db.Query(query, tableName)
	if err != nil {
		return false
	}
	defer rows.Close()

	var uniqueIndexes []string
	for rows.Next() {
		var seq int
		var indexName, origin string
		var unique int
		err := rows.Scan(&seq, &indexName, &unique, &origin)
		if err != nil {
			continue
		}
		if unique == 1 {
			uniqueIndexes = append(uniqueIndexes, indexName)
		}
	}

	// 检查列是否在唯一索引中
	for _, indexName := range uniqueIndexes {
		indexQuery := `PRAGMA index_info(?)`
		indexRows, err := db.Query(indexQuery, indexName)
		if err != nil {
			continue
		}

		for indexRows.Next() {
			var rank int
			var indexedColumnName string
			var dummy string
			err := indexRows.Scan(&rank, &indexedColumnName, &dummy)
			if err != nil {
				continue
			}
			if indexedColumnName == columnName {
				indexRows.Close()
				return true
			}
		}
		indexRows.Close()
	}

	return false
}

// parseDataTypeAndLength 解析数据类型和长度（用于SQLite等）
func (s *MetadataService) parseDataTypeAndLength(dataTypeStr string) (string, *int) {
	// 简单解析 VARCHAR(255) 这样的格式
	if strings.Contains(dataTypeStr, "(") && strings.Contains(dataTypeStr, ")") {
		parts := strings.SplitN(dataTypeStr, "(", 2)
		if len(parts) == 2 {
			typePart := parts[0]
			lengthPart := strings.TrimSuffix(parts[1], ")")
			if length, err := strconv.Atoi(lengthPart); err == nil {
				return typePart, &length
			}
		}
	}
	return dataTypeStr, nil
}

// scanMongoDBMetadata 扫描MongoDB元数据
func (s *MetadataService) scanMongoDBMetadata(ctx context.Context, client *mongo.Client, dataSourceID int64) (int, error) {
	// 获取数据库列表
	databaseNames, err := client.ListDatabaseNames(ctx, bson.D{})
	if err != nil {
		return 0, fmt.Errorf("获取数据库列表失败: %v", err)
	}

	count := 0
	for _, dbName := range databaseNames {
		// 跳过系统数据库
		if dbName == "admin" || dbName == "config" || dbName == "local" {
			continue
		}

		db := client.Database(dbName)

		// 获取集合列表
		collections, err := db.ListCollectionNames(ctx, bson.D{})
		if err != nil {
			log.Printf("获取数据库 %s 的集合列表失败: %v", dbName, err)
			continue
		}

		// 保存数据库信息
		dbProperties := map[string]interface{}{
			"collections":      collections,
			"collection_count": len(collections),
		}

		propertiesJSON, err := json.Marshal(dbProperties)
		if err != nil {
			log.Printf("序列化数据库属性失败: %v", err)
			continue
		}

		_, err = s.saveMetadata(model.Metadata{
			DataSourceID: dataSourceID,
			Type:         "database",
			Name:         dbName,
			Schema:       "",
			Properties:   string(propertiesJSON),
			Description:  fmt.Sprintf("MongoDB数据库: %s", dbName),
		})
		if err != nil {
			log.Printf("保存数据库元数据失败: %v", err)
			continue
		}
		count++

		// 保存每个集合的信息
		for _, collectionName := range collections {
			collectionProperties := map[string]interface{}{
				"database": dbName,
			}

			collectionJSON, err := json.Marshal(collectionProperties)
			if err != nil {
				log.Printf("序列化集合属性失败: %v", err)
				continue
			}

			collectionMetadataID, err := s.saveMetadata(model.Metadata{
				DataSourceID: dataSourceID,
				Type:         "collection",
				Name:         collectionName,
				Schema:       dbName,
				Properties:   string(collectionJSON),
				Description:  fmt.Sprintf("MongoDB集合: %s.%s", dbName, collectionName),
			})
			if err != nil {
				log.Printf("保存集合元数据失败: %v", err)
				continue
			}
			count++

			// 扫描集合的字段信息
			fieldCount, err := s.scanMongoDBCollectionFields(ctx, db, collectionName, dataSourceID, collectionMetadataID)
			if err != nil {
				log.Printf("扫描集合 %s 的字段信息失败: %v", collectionName, err)
			} else {
				count += fieldCount
			}
		}
	}

	return count, nil
}

// scanMongoDBCollectionFields 扫描MongoDB集合的字段信息
func (s *MetadataService) scanMongoDBCollectionFields(ctx context.Context, db *mongo.Database, collectionName string, dataSourceID, collectionMetadataID int64) (int, error) {
	collection := db.Collection(collectionName)

	// 获取样本文档来分析字段结构
	cursor, err := collection.Find(ctx, bson.D{})
	if err != nil {
		return 0, fmt.Errorf("查询集合文档失败: %v", err)
	}
	defer cursor.Close(ctx)

	fieldTypes := make(map[string]string)
	fieldNullability := make(map[string]bool)
	documentCount := 0
	maxSampleDocs := 100 // 最多分析100个文档

	for cursor.Next(ctx) && documentCount < maxSampleDocs {
		var document bson.M
		if err := cursor.Decode(&document); err != nil {
			continue
		}

		documentCount++
		s.analyzeDocumentFields(document, "", fieldTypes, fieldNullability)
	}

	count := 0
	for fieldName, fieldType := range fieldTypes {
		fieldProperties := map[string]interface{}{
			"data_type":    fieldType,
			"is_nullable":  fieldNullability[fieldName],
			"sample_count": documentCount,
		}

		fieldPropertiesJSON, err := json.Marshal(fieldProperties)
		if err != nil {
			log.Printf("序列化字段属性失败: %v", err)
			continue
		}

		_, err = s.saveMetadata(model.Metadata{
			DataSourceID: dataSourceID,
			Type:         "field",
			Name:         fieldName,
			Schema:       db.Name(),
			ParentID:     &collectionMetadataID,
			Properties:   string(fieldPropertiesJSON),
			Description:  fmt.Sprintf("MongoDB字段: %s.%s.%s", db.Name(), collectionName, fieldName),
		})
		if err != nil {
			log.Printf("保存字段元数据失败: %v", err)
			continue
		}
		count++
	}

	return count, nil
}

// analyzeDocumentFields 递归分析文档字段
func (s *MetadataService) analyzeDocumentFields(doc bson.M, prefix string, fieldTypes map[string]string, fieldNullability map[string]bool) {
	for key, value := range doc {
		fullFieldName := key
		if prefix != "" {
			fullFieldName = prefix + "." + key
		}

		// 确定字段类型
		fieldType := s.getBSONType(value)
		if existingType, exists := fieldTypes[fullFieldName]; exists {
			// 如果字段已存在且类型不同，标记为混合类型
			if existingType != fieldType {
				fieldTypes[fullFieldName] = "mixed"
			}
		} else {
			fieldTypes[fullFieldName] = fieldType
		}

		// 检查是否可为空（基于是否为nil）
		if value == nil {
			fieldNullability[fullFieldName] = true
		}

		// 递归处理嵌套对象
		if subDoc, ok := value.(bson.M); ok {
			s.analyzeDocumentFields(subDoc, fullFieldName, fieldTypes, fieldNullability)
		} else if subArray, ok := value.(bson.A); ok {
			// 分析数组中的元素类型
			for _, item := range subArray {
				if itemDoc, ok := item.(bson.M); ok {
					s.analyzeDocumentFields(itemDoc, fullFieldName+"[]", fieldTypes, fieldNullability)
				}
				break // 只分析第一个元素的类型
			}
		}
	}
}

// getBSONType 获取BSON值的类型描述
func (s *MetadataService) getBSONType(value interface{}) string {
	switch value.(type) {
	case string:
		return "string"
	case int32, int64, int:
		return "number"
	case float64, float32:
		return "float"
	case bool:
		return "boolean"
	case time.Time:
		return "date"
	case primitive.ObjectID:
		return "objectId"
	case bson.M:
		return "object"
	case bson.A:
		return "array"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}

// scanRedisMetadata 扫描Redis元数据
func (s *MetadataService) scanRedisMetadata(ctx context.Context, client *redis.Client, dataSourceID int64) (int, error) {
	// 获取Redis信息
	info, err := client.Info(ctx).Result()
	if err != nil {
		return 0, fmt.Errorf("获取Redis信息失败: %v", err)
	}

	// 解析Redis信息
	infoLines := strings.Split(info, "\r\n")
	infoMap := make(map[string]string)
	for _, line := range infoLines {
		if strings.Contains(line, ":") && !strings.HasPrefix(line, "#") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				infoMap[parts[0]] = parts[1]
			}
		}
	}

	// 保存Redis实例信息
	redisProperties := map[string]interface{}{
		"redis_version":            infoMap["redis_version"],
		"used_memory":              infoMap["used_memory_human"],
		"connected_clients":        infoMap["connected_clients"],
		"total_commands_processed": infoMap["total_commands_processed"],
		"uptime_in_seconds":        infoMap["uptime_in_seconds"],
	}

	propertiesJSON, err := json.Marshal(redisProperties)
	if err != nil {
		return 0, fmt.Errorf("序列化Redis属性失败: %v", err)
	}

	_, err = s.saveMetadata(model.Metadata{
		DataSourceID: dataSourceID,
		Type:         "redis_instance",
		Name:         "redis_server",
		Schema:       "",
		Properties:   string(propertiesJSON),
		Description:  "Redis服务器实例",
	})
	if err != nil {
		return 0, fmt.Errorf("保存Redis实例元数据失败: %v", err)
	}

	// 扫描各个数据库
	count := 1 // 已经保存了实例信息
	for dbIndex := 0; dbIndex < 16; dbIndex++ {
		// 切换到指定数据库
		client.Options().DB = dbIndex

		// 获取键的数量
		keyCount, err := client.DBSize(ctx).Result()
		if err != nil {
			log.Printf("获取Redis数据库 %d 的键数量失败: %v", dbIndex, err)
			continue
		}

		// 如果数据库为空，跳过
		if keyCount == 0 {
			continue
		}

		// 获取一些示例键的信息
		sampleKeys, err := client.Keys(ctx, "*").Result()
		if err != nil {
			log.Printf("获取Redis数据库 %d 的键列表失败: %v", dbIndex, err)
			continue
		}

		dbProperties := map[string]interface{}{
			"db_index":    dbIndex,
			"key_count":   keyCount,
			"sample_keys": sampleKeys[:min(10, len(sampleKeys))], // 只保存前10个键作为示例
		}

		dbJSON, err := json.Marshal(dbProperties)
		if err != nil {
			log.Printf("序列化Redis数据库属性失败: %v", err)
			continue
		}

		redisDBMetadataID, err := s.saveMetadata(model.Metadata{
			DataSourceID: dataSourceID,
			Type:         "redis_database",
			Name:         fmt.Sprintf("db%d", dbIndex),
			Schema:       "",
			Properties:   string(dbJSON),
			Description:  fmt.Sprintf("Redis数据库 %d，包含 %d 个键", dbIndex, keyCount),
		})
		if err != nil {
			log.Printf("保存Redis数据库元数据失败: %v", err)
			continue
		}
		count++

		// 扫描Redis键的类型信息
		keyTypeCount, err := s.scanRedisKeyTypes(ctx, client, dbIndex, dataSourceID, redisDBMetadataID, sampleKeys)
		if err != nil {
			log.Printf("扫描Redis数据库 %d 的键类型信息失败: %v", dbIndex, err)
		} else {
			count += keyTypeCount
		}
	}

	return count, nil
}

// scanRedisKeyTypes 扫描Redis键的类型信息
func (s *MetadataService) scanRedisKeyTypes(ctx context.Context, client *redis.Client, dbIndex int, dataSourceID, redisDBMetadataID int64, sampleKeys []string) (int, error) {
	count := 0
	keyTypes := make(map[string]int)

	// 切换到指定数据库
	pipe := client.Pipeline()
	for _, key := range sampleKeys {
		pipe.Type(ctx, key)
	}

	cmds, err := pipe.Exec(ctx)
	if err != nil {
		return 0, fmt.Errorf("批量获取键类型失败: %v", err)
	}

	// 统计键类型分布
	for i, cmd := range cmds {
		if i >= len(sampleKeys) {
			break
		}

		typeCmd := cmd.(*redis.StringCmd)
		keyType, err := typeCmd.Result()
		if err != nil {
			continue
		}

		keyTypes[keyType]++
	}

	// 保存每种键类型的信息
	for keyType, typeCount := range keyTypes {
		typeProperties := map[string]interface{}{
			"key_type":  keyType,
			"key_count": typeCount,
			"db_index":  dbIndex,
		}

		typeJSON, err := json.Marshal(typeProperties)
		if err != nil {
			log.Printf("序列化Redis键类型属性失败: %v", err)
			continue
		}

		_, err = s.saveMetadata(model.Metadata{
			DataSourceID: dataSourceID,
			Type:         "redis_key_type",
			Name:         fmt.Sprintf("db%d_%s", dbIndex, keyType),
			Schema:       "",
			ParentID:     &redisDBMetadataID,
			Properties:   string(typeJSON),
			Description:  fmt.Sprintf("Redis数据库 %d 中的 %s 类型键，共 %d 个", dbIndex, keyType, typeCount),
		})
		if err != nil {
			log.Printf("保存Redis键类型元数据失败: %v", err)
			continue
		}
		count++
	}

	return count, nil
}

// GetMetadataList 获取元数据列表
func (s *MetadataService) GetMetadataList(req model.GetMetadataRequest) (model.MetadataListResponse, error) {
	var response model.MetadataListResponse

	// 构建查询条件
	query := "SELECT id, data_source_id, type, name, `schema`, parent_id, properties, description, created_at, updated_at FROM metadata WHERE 1=1"
	var args []interface{}

	if req.DataSourceID > 0 {
		query += " AND data_source_id = ?"
		args = append(args, req.DataSourceID)
	}

	if req.Type != "" {
		query += " AND type = ?"
		args = append(args, req.Type)
	}

	if req.Schema != "" {
		query += " AND `schema` = ?"
		args = append(args, req.Schema)
	}

	query += " ORDER BY type, name"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return response, err
	}
	defer rows.Close()

	var metadata []model.Metadata
	for rows.Next() {
		var meta model.Metadata
		err := rows.Scan(&meta.ID, &meta.DataSourceID, &meta.Type, &meta.Name, &meta.Schema,
			&meta.ParentID, &meta.Properties, &meta.Description, &meta.CreatedAt, &meta.UpdatedAt)
		if err != nil {
			continue
		}
		metadata = append(metadata, meta)
	}

	response.Metadata = metadata
	response.Total = len(metadata)

	return response, nil
}

// GetColumnList 获取列信息列表
func (s *MetadataService) GetColumnList(req model.GetColumnsRequest) (model.ColumnListResponse, error) {
	var response model.ColumnListResponse

	// 构建查询条件
	query := `SELECT id, table_id, data_source_id, name, data_type, data_length, data_precision, data_scale,
			  is_nullable, is_primary_key, is_unique, is_auto_increment, default_value, column_comment, ordinal_position,
			  created_at, updated_at FROM metadata_columns WHERE 1=1`
	var args []interface{}

	if req.TableID > 0 {
		query += " AND table_id = ?"
		args = append(args, req.TableID)
	}

	if req.DataSourceID > 0 {
		query += " AND data_source_id = ?"
		args = append(args, req.DataSourceID)
	}

	query += " ORDER BY ordinal_position, name"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return response, err
	}
	defer rows.Close()

	var columns []model.MetadataColumn
	for rows.Next() {
		var column model.MetadataColumn
		err := rows.Scan(&column.ID, &column.TableID, &column.DataSourceID, &column.Name, &column.DataType,
			&column.DataLength, &column.DataPrecision, &column.DataScale, &column.IsNullable,
			&column.IsPrimaryKey, &column.IsUnique, &column.IsAutoIncrement, &column.DefaultValue,
			&column.ColumnComment, &column.OrdinalPosition, &column.CreatedAt, &column.UpdatedAt)
		if err != nil {
			continue
		}
		columns = append(columns, column)
	}

	response.Columns = columns
	response.Total = len(columns)

	return response, nil
}

// min 返回两个整数中的较小值
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
