package service

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"openboard-backend/model"
)

// QueryService 查询服务
type QueryService struct {
	factory *DatabaseFactory
}

// NewQueryService 创建查询服务实例
func NewQueryService() *QueryService {
	return &QueryService{
		factory: &DatabaseFactory{},
	}
}

// ExecuteQuery 执行查询
func (s *QueryService) ExecuteQuery(req model.ExecuteQueryRequest, metadata model.Metadata, dataSource model.DataSource) (*model.QueryResult, error) {
	// 获取数据库实例
	db := s.factory.CreateDatabase(dataSource.Type)
	if db == nil {
		return nil, fmt.Errorf("unsupported database type: %s", dataSource.Type)
	}

	// 构建SQL语句
	sql, err := s.BuildSQL(req.Config, metadata, dataSource.Type)
	if err != nil {
		return nil, fmt.Errorf("failed to build SQL: %v", err)
	}

	// 创建执行请求
	execReq := model.ExecuteQueryRequest{
		SQL:        sql,
		MetadataID: req.MetadataID,
	}

	// 执行查询
	return s.executeQueryWithDB(execReq, metadata, dataSource, db)
}

// ValidateQuery 验证查询
func (s *QueryService) ValidateQuery(req model.ValidateQueryRequest, metadata model.Metadata, dataSource model.DataSource) (*model.ValidateQueryResponse, error) {
	// 获取数据库实例
	db := s.factory.CreateDatabase(dataSource.Type)
	if db == nil {
		return &model.ValidateQueryResponse{
			Valid:         false,
			Error:         fmt.Sprintf("unsupported database type: %s", dataSource.Type),
			GeneratedSQL:  "",
		}, nil
	}

	// 构建SQL语句
	sql, err := s.BuildSQL(req.Config, metadata, dataSource.Type)
	if err != nil {
		return &model.ValidateQueryResponse{
			Valid:         false,
			Error:         fmt.Sprintf("failed to build SQL: %v", err),
			GeneratedSQL:  "",
		}, nil
	}

	// 创建验证请求
	validateReq := model.ValidateQueryRequest{
		SQL:        sql,
		MetadataID: req.MetadataID,
	}

	// 验证SQL语法
	return s.validateQueryWithDB(validateReq, metadata, dataSource, db)
}

// BuildSQL 构建SQL语句
func (s *QueryService) BuildSQL(config model.QueryConfig, metadata model.Metadata, dbType string) (string, error) {
	if len(config.SelectedFields) == 0 {
		return "", fmt.Errorf("no fields selected")
	}

	var sql strings.Builder
	
	// SELECT子句
	sql.WriteString("SELECT ")
	
	// 如果没有指定类型，默认为简单查询
	queryType := config.Type
	if queryType == "" {
		queryType = model.QueryTypeSelect
	}
	
	if queryType == model.QueryTypeSelect {
		// 简单查询 - 对字段名进行引用
		var quotedFields []string
		for _, field := range config.SelectedFields {
			quotedFields = append(quotedFields, s.quoteIdentifier(field, dbType))
		}
		sql.WriteString(strings.Join(quotedFields, ", "))
	} else if queryType == model.QueryTypeAggregate {
		// 聚合查询
		var selectParts []string
		
		// 添加分组字段 - 对字段名进行引用
		for _, field := range config.Aggregate.GroupBy {
			selectParts = append(selectParts, s.quoteIdentifier(field, dbType))
		}
		
		// 添加聚合函数 - 对字段名进行引用，别名根据情况决定是否引用
		for _, aggFunc := range config.Aggregate.Functions {
			quotedField := s.quoteIdentifier(aggFunc.Field, dbType)
			if aggFunc.Alias != "" {
				// 别名只在包含特殊字符或是关键字时才引用
				alias := aggFunc.Alias
				if s.isSQLKeyword(alias) || strings.ContainsAny(alias, " -+*/%=!<>&|^ ") {
					alias = s.quoteIdentifier(alias, dbType)
				}
				selectParts = append(selectParts, fmt.Sprintf("%s(%s) AS %s", aggFunc.Function, quotedField, alias))
			} else {
				selectParts = append(selectParts, fmt.Sprintf("%s(%s)", aggFunc.Function, quotedField))
			}
		}
		
		sql.WriteString(strings.Join(selectParts, ", "))
	}
	
	// FROM子句 - 对表名进行引用
	sql.WriteString(fmt.Sprintf(" FROM %s", s.quoteTableName(metadata, dbType)))
	
	// WHERE子句
	if len(config.Filters) > 0 {
		sql.WriteString(" WHERE ")
		var conditions []string
		
		for _, filter := range config.Filters {
			condition := s.buildFilterCondition(filter, dbType)
			conditions = append(conditions, condition)
		}
		
		sql.WriteString(strings.Join(conditions, " AND "))
	}
	
	// GROUP BY子句 - 对字段名进行引用
	if config.Type == model.QueryTypeAggregate && len(config.Aggregate.GroupBy) > 0 {
		var quotedGroupBy []string
		for _, field := range config.Aggregate.GroupBy {
			quotedGroupBy = append(quotedGroupBy, s.quoteIdentifier(field, dbType))
		}
		sql.WriteString(fmt.Sprintf(" GROUP BY %s", strings.Join(quotedGroupBy, ", ")))
	}
	
	return sql.String(), nil
}

// executeQueryWithDB 使用指定数据库执行查询
func (s *QueryService) executeQueryWithDB(req model.ExecuteQueryRequest, metadata model.Metadata, dataSource model.DataSource, db DatabaseInterface) (*model.QueryResult, error) {
	startTime := time.Now()
	
	// 获取数据库连接
	conn, err := s.getDatabaseConnection(dataSource, db)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}
	defer conn.Close()
	
	// 执行查询
	rows, err := conn.Query(req.SQL)
	if err != nil {
		return nil, fmt.Errorf("query execution failed: %v", err)
	}
	defer rows.Close()
	
	// 获取列信息
	columns, err := rows.ColumnTypes()
	if err != nil {
		return nil, fmt.Errorf("failed to get column types: %v", err)
	}
	
	// 构建列信息
	var columnInfo []map[string]interface{}
	for _, col := range columns {
		nullable, _ := col.Nullable()
		columnInfo = append(columnInfo, map[string]interface{}{
			"name":     col.Name(),
			"type":     col.DatabaseTypeName(),
			"nullable": nullable,
		})
	}
	
	// 读取数据
	var data []map[string]interface{}
	for rows.Next() {
		// 创建值容器
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range columns {
			valuePtrs[i] = &values[i]
		}
		
		// 扫描行数据
		if err := rows.Scan(valuePtrs...); err != nil {
			log.Printf("Failed to scan row: %v", err)
			continue
		}
		
		// 构建行数据
		row := make(map[string]interface{})
		for i, col := range columns {
			columnName := col.Name()
			if values[i] != nil {
				// 处理字节切片，转换为字符串
				switch v := values[i].(type) {
				case []uint8:
					row[columnName] = string(v)
				default:
					row[columnName] = values[i]
				}
			} else {
				row[columnName] = nil
			}
		}
		data = append(data, row)
	}
	
	// 检查扫描错误
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row scanning error: %v", err)
	}
	
	executionTime := time.Since(startTime).Milliseconds()
	
	return &model.QueryResult{
		Columns:      columnInfo,
		Data:         data,
		Total:        int64(len(data)),
		ExecutionTime: executionTime,
	}, nil
}

// validateQueryWithDB 使用指定数据库验证查询
func (s *QueryService) validateQueryWithDB(req model.ValidateQueryRequest, metadata model.Metadata, dataSource model.DataSource, db DatabaseInterface) (*model.ValidateQueryResponse, error) {
	// 获取数据库连接
	conn, err := s.getDatabaseConnection(dataSource, db)
	if err != nil {
		return &model.ValidateQueryResponse{
			Valid:         false,
			Error:         fmt.Sprintf("failed to connect to database: %v", err),
			GeneratedSQL:  req.SQL,
		}, nil
	}
	defer conn.Close()
	
	// 使用EXPLAIN验证SQL语法（支持的数据库）
	var explainSQL string
	switch dataSource.Type {
	case model.DataSourceMySQL, model.DataSourcePostgreSQL:
		explainSQL = fmt.Sprintf("EXPLAIN %s", req.SQL)
	case model.DataSourceSQLite:
		explainSQL = fmt.Sprintf("EXPLAIN QUERY PLAN %s", req.SQL)
	case model.DataSourceSQLServer:
		explainSQL = fmt.Sprintf("SET SHOWPLAN_TEXT ON; %s; SET SHOWPLAN_TEXT OFF", req.SQL)
	default:
		// 对于不支持的数据库，尝试执行一个LIMIT 0的查询
		explainSQL = fmt.Sprintf("%s LIMIT 0", req.SQL)
	}
	
	// 执行验证查询
	_, err = conn.Query(explainSQL)
	if err != nil {
		return &model.ValidateQueryResponse{
			Valid:         false,
			Error:         fmt.Sprintf("SQL syntax error: %v", err),
			GeneratedSQL:  req.SQL,
		}, nil
	}
	
	return &model.ValidateQueryResponse{
		Valid:         true,
		GeneratedSQL:  req.SQL,
	}, nil
}

// getDatabaseConnection 获取数据库连接
func (s *QueryService) getDatabaseConnection(dataSource model.DataSource, db DatabaseInterface) (*sql.DB, error) {
	connStr := db.GetConnectionString(dataSource)
	driverName := db.GetDriverName()
	
	return sql.Open(driverName, connStr)
}

// getTableName 获取表名
func (s *QueryService) getTableName(metadata model.Metadata) string {
	if metadata.Schema != "" && metadata.Schema != "null" {
		return fmt.Sprintf("%s.%s", metadata.Schema, metadata.Name)
	}
	return metadata.Name
}

// quoteTableName 对表名进行引用
func (s *QueryService) quoteTableName(metadata model.Metadata, dbType string) string {
	if metadata.Schema != "" && metadata.Schema != "null" {
		quotedSchema := s.quoteIdentifier(metadata.Schema, dbType)
		quotedName := s.quoteIdentifier(metadata.Name, dbType)
		return fmt.Sprintf("%s.%s", quotedSchema, quotedName)
	}
	return s.quoteIdentifier(metadata.Name, dbType)
}

// buildFilterCondition 构建筛选条件
func (s *QueryService) buildFilterCondition(filter model.QueryFilter, dbType string) string {
	// 对字段名进行引用，防止关键字冲突
	quotedField := s.quoteIdentifier(filter.Field, dbType)
	
	// 对值进行转义，防止SQL注入
	escapedValue := s.escapeSQLValue(filter.Value, dbType)
	
	switch filter.Operator {
	case "=", "!=", ">", ">=", "<", "<=":
		return fmt.Sprintf("%s %s %s", quotedField, filter.Operator, escapedValue)
	case "LIKE":
		return fmt.Sprintf("%s LIKE %s", quotedField, s.escapeSQLValue("%"+filter.Value+"%", dbType))
	case "NOT LIKE":
		return fmt.Sprintf("%s NOT LIKE %s", quotedField, s.escapeSQLValue("%"+filter.Value+"%", dbType))
	case "IS NULL":
		return fmt.Sprintf("%s IS NULL", quotedField)
	case "IS NOT NULL":
		return fmt.Sprintf("%s IS NOT NULL", quotedField)
	default:
		return fmt.Sprintf("%s = %s", quotedField, escapedValue)
	}
}

// escapeSQLValue 转义SQL值，防止注入
func (s *QueryService) escapeSQLValue(value string, dbType string) string {
	if value == "" {
		return "''"
	}
	
	// 替换单引号
	escaped := strings.ReplaceAll(value, "'", "''")
	
	// 根据数据库类型处理特殊字符
	switch dbType {
	case "mysql":
		// MySQL特殊处理
		escaped = strings.ReplaceAll(escaped, "\\", "\\\\")
		escaped = strings.ReplaceAll(escaped, "\x00", "\\0")
		escaped = strings.ReplaceAll(escaped, "\n", "\\n")
		escaped = strings.ReplaceAll(escaped, "\r", "\\r")
		escaped = strings.ReplaceAll(escaped, "\x1a", "\\Z")
	case "postgresql":
		// PostgreSQL特殊处理
		escaped = strings.ReplaceAll(escaped, "\\", "\\\\")
	case "sqlite":
		// SQLite特殊处理
		escaped = strings.ReplaceAll(escaped, "\\", "\\\\")
	case "sqlserver":
		// SQL Server特殊处理
		escaped = strings.ReplaceAll(escaped, "'", "''")
	}
	
	return fmt.Sprintf("'%s'", escaped)
}

// quoteIdentifier 对SQL标识符进行引用，防止关键字冲突
func (s *QueryService) quoteIdentifier(identifier string, dbType string) string {
	if identifier == "" {
		return identifier
	}
	
	// 如果已经包含引用，直接返回
	if (strings.HasPrefix(identifier, "`") && strings.HasSuffix(identifier, "`")) ||
		(strings.HasPrefix(identifier, "\"") && strings.HasSuffix(identifier, "\"")) ||
		(strings.HasPrefix(identifier, "[") && strings.HasSuffix(identifier, "]")) {
		return identifier
	}
	
	// 检查是否为SQL关键字
	if s.isSQLKeyword(identifier) {
		// 根据数据库类型使用不同的引用符号
		switch dbType {
		case "mysql":
			return fmt.Sprintf("`%s`", identifier)
		case "postgresql", "sqlite":
			return fmt.Sprintf("\"%s\"", identifier)
		case "sqlserver":
			return fmt.Sprintf("[%s]", identifier)
		default:
			return fmt.Sprintf("`%s`", identifier)
		}
	}
	
	// 检查是否包含特殊字符或空格
	if strings.ContainsAny(identifier, " -+*/%=!<>&|^") || strings.Contains(identifier, " ") {
		// 根据数据库类型使用不同的引用符号
		switch dbType {
		case "mysql":
			return fmt.Sprintf("`%s`", identifier)
		case "postgresql", "sqlite":
			return fmt.Sprintf("\"%s\"", identifier)
		case "sqlserver":
			return fmt.Sprintf("[%s]", identifier)
		default:
			return fmt.Sprintf("`%s`", identifier)
		}
	}
	
	return identifier
}

// isSQLKeyword 检查是否为SQL关键字
func (s *QueryService) isSQLKeyword(word string) bool {
	upperWord := strings.ToUpper(word)
	
	keywords := []string{
		// SQL保留关键字
		"SELECT", "FROM", "WHERE", "INSERT", "UPDATE", "DELETE", "CREATE", "DROP",
		"ALTER", "INDEX", "TABLE", "DATABASE", "SCHEMA", "VIEW", "TRIGGER", "PROCEDURE",
		"FUNCTION", "JOIN", "INNER", "LEFT", "RIGHT", "FULL", "OUTER", "CROSS", "UNION",
		"GROUP", "BY", "ORDER", "HAVING", "LIMIT", "OFFSET", "DISTINCT", "ALL", "ANY",
		"SOME", "EXISTS", "IN", "NOT", "NULL", "TRUE", "FALSE", "CASE", "WHEN", "THEN",
		"ELSE", "END", "IF", "COALESCE", "ISNULL", "NULLIF", "CAST", "CONVERT",
		"AND", "OR", "XOR", "BETWEEN", "LIKE", "ILIKE", "REGEXP", "RLIKE", "SIMILAR",
		"AS", "ON", "USING", "NATURAL", "PARTITION", "OVER", "WINDOW", "ROW", "ROWS",
		"RANGE", "UNBOUNDED", "PRECEDING", "FOLLOWING", "CURRENT", "ROW", "FIRST",
		"LAST", "VALUE", "IGNORE", "RESPECT", "NULLS", "ASC", "DESC", "NULLS FIRST",
		"NULLS LAST", "PRIMARY", "KEY", "FOREIGN", "REFERENCES", "UNIQUE", "CHECK",
		"CONSTRAINT", "DEFAULT", "AUTO_INCREMENT", "IDENTITY", "SERIAL", "BIGINT",
		"INTEGER", "INT", "SMALLINT", "TINYINT", "DECIMAL", "NUMERIC", "FLOAT", "REAL",
		"DOUBLE", "PRECISION", "MONEY", "SMALLMONEY", "DATE", "TIME", "DATETIME",
		"TIMESTAMP", "YEAR", "MONTH", "DAY", "HOUR", "MINUTE", "SECOND", "CHAR",
		"VARCHAR", "NCHAR", "NVARCHAR", "TEXT", "NTEXT", "BINARY", "VARBINARY",
		"IMAGE", "BLOB", "CLOB", "NCLOB", "BOOLEAN", "BIT", "ENUM", "SET", "JSON",
		"XML", "GEOMETRY", "POINT", "LINESTRING", "POLYGON", "MULTIPOINT", "MULTILINE",
		"MULTIPOLYGON", "GEOMETRYCOLLECTION", "TEMPORARY", "TEMP", "GLOBAL", "LOCAL",
		"SESSION", "TRANSACTION", "COMMIT", "ROLLBACK", "SAVEPOINT", "RELEASE", "LOCK",
		"UNLOCK", "TABLES", "READ", "WRITE", "LOW_PRIORITY", "HIGH_PRIORITY", "DELAYED",
		"IGNORE", "REPLACE", "STRAIGHT_JOIN", "SQL_BUFFER_RESULT", "SQL_CACHE",
		"SQL_NO_CACHE", "SQL_CALC_FOUND_ROWS", "SQL_BIG_RESULT", "SQL_SMALL_RESULT",
		"MAX_STATEMENT_TIME", "RESOURCE_GROUP", "FOR", "UPDATE", "SHARE", "MODE",
		"PARTITION", "SUBPARTITION", "REORGANIZE", "REBUILD", "OPTIMIZE", "ANALYZE",
		"CHECK", "REPAIR", "TRUNCATE", "RENAME", "BACKUP", "RESTORE", "MASTER", "RESET",
		"FLUSH", "SHOW", "DESCRIBE", "EXPLAIN", "INFORMATION_SCHEMA", "MYSQL",
		"PERFORMANCE_SCHEMA", "SYS", "USER", "CURRENT_USER", "SESSION_USER", "SYSTEM_USER",
		"DATABASE", "SCHEMA", "VERSION", "NOW", "CURRENT_DATE", "CURRENT_TIME",
		"CURRENT_TIMESTAMP", "LOCALTIME", "LOCALTIMESTAMP", "SYSDATE", "UNIX_TIMESTAMP",
		"FROM_UNIXTIME", "UTC_DATE", "UTC_TIME", "UTC_TIMESTAMP", "CURDATE", "CURTIME",
		"DATE_ADD", "DATE_SUB", "ADDDATE", "SUBDATE", "DATEDIFF", "TIMEDIFF",
		"TIMESTAMPADD", "TIMESTAMPDIFF", "PERIOD_ADD", "PERIOD_DIFF", "TO_DAYS",
		"FROM_DAYS", "DAYOFYEAR", "WEEKOFYEAR", "YEARWEEK", "WEEKDAY", "DAYOFWEEK",
		"DAYNAME", "MONTHNAME", "STR_TO_DATE", "DATE_FORMAT", "TIME_FORMAT", "EXTRACT",
		"SEC_TO_TIME", "TIME_TO_SEC", "MAKEDATE", "MAKETIME", "QUARTER", "HOUR",
		"MINUTE", "SECOND", "MICROSECOND", "DAY", "MONTH", "YEAR", "WEEK", "DAYOFMONTH",
		"DAYOFWEEK", "DAYOFYEAR", "LAST_DAY", "IF", "IFNULL", "NULLIF", "COALESCE",
		"CASE", "WHEN", "THEN", "ELSE", "END", "CAST", "CONVERT", "BINARY", "CHARACTER",
		"SET", "COLLATE", "DEFAULT", "PRIMARY", "KEY", "FOREIGN", "REFERENCES",
		"UNIQUE", "CHECK", "CONSTRAINT", "INDEX", "FULLTEXT", "SPATIAL", "HASH",
		"BTREE", "RTREE", "CLUSTERED", "NONCLUSTERED", "TEMPORARY", "TEMP", "MEMORY",
		"ENGINE", "AUTO_INCREMENT", "DEFAULT_CHARSET", "COLLATION", "ROW_FORMAT",
		"KEY_BLOCK_SIZE", "COMMENT", "VISIBLE", "INVISIBLE", "ALGORITHM", "LOCK",
		"DEFINER", "SQL", "SECURITY", "INVOKER", "DETERMINISTIC", "NO", "READS",
		"MODIFIES", "CONTAINS", "LANGUAGE", "EXTERNAL", "PARAMETER", "DATA", "RETURNS",
		"BEGIN", "CHAIN", "RELEASE", "SAVEPOINT", "TABLES", "UNLOCK", "READ", "WRITE",
		"LOCAL", "CONCURRENT", "IGNORE", "REPLACE", "DELAYED", "BUFFER_RESULT", "CACHE",
		"NO_CACHE", "CALC_FOUND_ROWS", "STRAIGHT_JOIN", "BIG_RESULT", "SMALL_RESULT",
		"STATEMENT_TIME", "RESOURCE_GROUP", "FOR", "UPDATE", "SHARE", "MODE",
		
		// 常见的字段名关键字
		"order", "group", "key", "value", "type", "name", "desc", "asc", "limit",
		"offset", "count", "sum", "avg", "min", "max", "status", "date", "time",
		"timestamp", "created", "updated", "deleted", "active", "enabled", "disabled",
		"public", "private", "protected", "internal", "external", "system", "user",
		"admin", "guest", "role", "permission", "access", "level", "priority", "category",
		"class", "interface", "abstract", "final", "static", "const", "var", "let",
		"function", "method", "property", "attribute", "field", "column", "row", "record",
		"table", "view", "index", "constraint", "trigger", "procedure", "function",
		"package", "import", "export", "default", "namespace", "using", "try", "catch",
		"finally", "throw", "throws", "return", "break", "continue", "goto", "switch",
		"case", "while", "do", "for", "foreach", "in", "of", "with", "yield", "async",
		"await", "new", "delete", "this", "self", "parent", "super", "extends", "implements",
		"override", "virtual", "abstract", "interface", "enum", "struct", "union", "typedef",
		"id", "uuid", "guid", "index", "position", "sort", "rank", "score", "weight",
		"size", "length", "width", "height", "depth", "total", "amount", "price", "cost",
		"quantity", "number", "text", "content", "data", "info", "description", "comment",
		"note", "remark", "title", "subject", "body", "message", "email", "phone", "address",
		"location", "country", "city", "state", "province", "zip", "code", "token", "hash",
		"password", "pass", "pwd", "secret", "salt", "key", "private_key", "public_key",
		"class", "interface", "abstract", "final", "static", "const", "var", "let",
		"function", "method", "property", "attribute", "field", "column", "row", "record",
		"table", "view", "index", "constraint", "trigger", "procedure", "function",
		"package", "import", "export", "default", "namespace", "using", "try", "catch",
		"finally", "throw", "throws", "return", "break", "continue", "goto", "switch",
		"case", "while", "do", "for", "foreach", "in", "of", "with", "yield", "async",
		"await", "new", "delete", "this", "self", "parent", "super", "extends", "implements",
		"override", "virtual", "abstract", "interface", "enum", "struct", "union", "typedef",
	}
	
	for _, keyword := range keywords {
		if upperWord == keyword {
			return true
		}
	}
	
	return false
}

// ParseQueryConfig 解析查询配置
func (s *QueryService) ParseQueryConfig(configStr string) (*model.QueryConfig, error) {
	var config model.QueryConfig
	err := json.Unmarshal([]byte(configStr), &config)
	if err != nil {
		return nil, fmt.Errorf("failed to parse query config: %v", err)
	}
	return &config, nil
}

// SerializeQueryConfig 序列化查询配置
func (s *QueryService) SerializeQueryConfig(config model.QueryConfig) (string, error) {
	data, err := json.Marshal(config)
	if err != nil {
		return "", fmt.Errorf("failed to serialize query config: %v", err)
	}
	return string(data), nil
}