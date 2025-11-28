package repository

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"openboard-backend/model"
)

// quoteIdentifier 对SQL标识符进行引用，防止关键字冲突
func quoteIdentifier(identifier string, dbType string) string {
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
	if isSQLKeyword(identifier) {
		// 根据数据库类型使用不同的引用符号
		switch dbType {
		case "mysql":
			return fmt.Sprintf("`%s`", identifier)
		case "postgresql", "sqlite":
			return fmt.Sprintf("\"%s\"", identifier)
		case "sqlserver":
			return fmt.Sprintf("[%s]", identifier)
		default:
			// 默认使用双引号
			return fmt.Sprintf("\"%s\"", identifier)
		}
	}
	
	return identifier
}

// isSQLKeyword 检查是否为SQL关键字
func isSQLKeyword(word string) bool {
	upperWord := strings.ToUpper(word)
	
	keywords := []string{
		// SQL保留关键字
		"SELECT", "FROM", "WHERE", "INSERT", "UPDATE", "DELETE", "CREATE", "DROP",
		"ALTER", "TABLE", "INDEX", "VIEW", "DATABASE", "SCHEMA", "PRIMARY", "KEY",
		"FOREIGN", "REFERENCES", "UNIQUE", "NULL", "NOT", "AND", "OR", "IN", "EXISTS",
		"BETWEEN", "LIKE", "ORDER", "BY", "GROUP", "HAVING", "LIMIT", "OFFSET",
		"JOIN", "INNER", "LEFT", "RIGHT", "FULL", "OUTER", "ON", "AS", "DISTINCT",
		"COUNT", "SUM", "AVG", "MIN", "MAX", "UNION", "ALL", "TOP", "WITH",
		"CASE", "WHEN", "THEN", "ELSE", "END", "IF", "ELSEIF", "WHILE", "BEGIN",
		"END", "TRANSACTION", "COMMIT", "ROLLBACK", "SAVEPOINT", "RELEASE",
		"GRANT", "REVOKE", "PRIVILEGES", "USER", "ROLE", "SESSION", "LOCAL",
		"TEMPORARY", "TEMP", "GLOBAL", "PUBLIC", "CHECK", "DEFAULT", "CONSTRAINT",
		"TRIGGER", "PROCEDURE", "FUNCTION", "RETURN", "CALL", "EXEC", "EXECUTE",
		"DECLARE", "CURSOR", "FETCH", "CLOSE", "OPEN", "LOOP", "FOR", "DO",
		"TRUE", "FALSE", "UNKNOWN", "IS", "ISNULL", "COALESCE", "NULLIF",
		"CAST", "CONVERT", "EXTRACT", "SUBSTRING", "TRIM", "UPPER", "LOWER",
		"LENGTH", "CHAR_LENGTH", "POSITION", "REPLACE", "CONCAT", "NOW", "CURRENT_DATE",
		"CURRENT_TIME", "CURRENT_TIMESTAMP", "INTERVAL", "DATE", "TIME", "TIMESTAMP",
		// 特定数据库的关键字
		"QUERIES", "QUERY", "METADATA", "EXECUTION", "HISTORY", "RESULTS",
		"ID", "TITLE", "DESCRIPTION", "TYPE", "CONFIG", "SQL", "CREATED_BY",
		"CREATED_AT", "UPDATED_AT", "METADATA_ID", "EXECUTED_BY", "EXECUTION_TIME_MS",
		"RESULT_COUNT", "STATUS", "ERROR_MESSAGE", "EXECUTED_AT", "QUERY_ID",
	}
	
	for _, keyword := range keywords {
		if upperWord == keyword {
			return true
		}
	}
	
	return false
}

// getSafeTableName 获取安全的表名（带引号）
func getSafeTableName() string {
	// "queries" 是一个SQL关键字，需要引用
	return quoteIdentifier("queries", "mysql") // 默认使用mysql风格，可以根据实际数据库类型调整
}

// getSafeColumnName 获取安全的列名（带引号）
func getSafeColumnName(columnName string) string {
	return quoteIdentifier(columnName, "mysql") // 默认使用mysql风格，可以根据实际数据库类型调整
}

// QueryRepository 查询仓库
type QueryRepository struct {
	db *sql.DB
}

// NewQueryRepository 创建查询仓库实例
func NewQueryRepository(db *sql.DB) *QueryRepository {
	return &QueryRepository{db: db}
}

// Create 创建查询
func (r *QueryRepository) Create(query *model.Query) error {
	query.CreatedAt = time.Now()
	query.UpdatedAt = time.Now()

	safeTable := getSafeTableName()
	querySQL := fmt.Sprintf(`
		INSERT INTO %s (%s, %s, %s, %s, %s, %s, %s, %s, %s)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		safeTable,
		getSafeColumnName("title"),
		getSafeColumnName("description"),
		getSafeColumnName("type"),
		getSafeColumnName("metadata_id"),
		getSafeColumnName("config"),
		getSafeColumnName("sql"),
		getSafeColumnName("created_by"),
		getSafeColumnName("created_at"),
		getSafeColumnName("updated_at"),
	)
	result, err := r.db.Exec(querySQL,
		query.Title,
		query.Description,
		query.Type,
		query.MetadataID,
		query.Config,
		query.SQL,
		query.CreatedBy,
		query.CreatedAt,
		query.UpdatedAt,
	)

	if err != nil {
		log.Printf("Failed to execute query creation: %v\nQuery: %s\nParams: %+v", err, querySQL, []interface{}{
			query.Title,
			query.Description,
			query.Type,
			query.MetadataID,
			query.Config,
			query.SQL,
			query.CreatedBy,
			query.CreatedAt,
			query.UpdatedAt,
		})
	} else {
		rowsAffected, _ := result.RowsAffected()
		log.Printf("Query created successfully. Rows affected: %d", rowsAffected)
	}

	if err != nil {

		return fmt.Errorf("failed to create query: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %v", err)
	}

	query.ID = id
	println(query.ID)
	return nil
}

// Update 更新查询
func (r *QueryRepository) Update(query *model.Query) error {
	query.UpdatedAt = time.Now()

	safeTable := getSafeTableName()
	querySQL := fmt.Sprintf(`
		UPDATE %s 
		SET %s = ?, %s = ?, %s = ?, %s = ?, %s = ?, %s = ?
		WHERE %s = ?
	`,
		safeTable,
		getSafeColumnName("title"),
		getSafeColumnName("description"),
		getSafeColumnName("type"),
		getSafeColumnName("config"),
		getSafeColumnName("sql"),
		getSafeColumnName("updated_at"),
		getSafeColumnName("id"),
	)

	_, err := r.db.Exec(querySQL,
		query.Title,
		query.Description,
		query.Type,
		query.Config,
		query.SQL,
		query.UpdatedAt,
		query.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update query: %v", err)
	}

	return nil
}

// GetByID 根据ID获取查询
func (r *QueryRepository) GetByID(id int64) (*model.Query, error) {
	safeTable := getSafeTableName()
	querySQL := fmt.Sprintf(`
		SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s, %s
		FROM %s
		WHERE %s = ?
	`,
		getSafeColumnName("id"),
		getSafeColumnName("title"),
		getSafeColumnName("description"),
		getSafeColumnName("type"),
		getSafeColumnName("metadata_id"),
		getSafeColumnName("config"),
		getSafeColumnName("sql"),
		getSafeColumnName("created_by"),
		getSafeColumnName("created_at"),
		getSafeColumnName("updated_at"),
		safeTable,
		getSafeColumnName("id"),
	)

	var query model.Query
	var createdAt, updatedAt time.Time

	err := r.db.QueryRow(querySQL, id).Scan(
		&query.ID,
		&query.Title,
		&query.Description,
		&query.Type,
		&query.MetadataID,
		&query.Config,
		&query.SQL,
		&query.CreatedBy,
		&createdAt,
		&updatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("query not found")
		}
		return nil, fmt.Errorf("failed to get query: %v", err)
	}

	query.CreatedAt = createdAt
	query.UpdatedAt = updatedAt

	return &query, nil
}

// List 获取查询列表
func (r *QueryRepository) List(req model.QueryListRequest) (*model.QueryListResponse, error) {
	whereConditions := []string{}
	args := []interface{}{}

	safeQueriesTable := getSafeTableName()
	safeMetadataTable := quoteIdentifier("metadata", "mysql")

	// 构建WHERE条件
	if req.MetadataID > 0 {
		whereConditions = append(whereConditions, fmt.Sprintf("q.%s = ?", getSafeColumnName("metadata_id")))
		args = append(args, req.MetadataID)
	}

	if req.Type != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("q.%s = ?", getSafeColumnName("type")))
		args = append(args, req.Type)
	}

	// 构建基础查询
	baseQuery := fmt.Sprintf(`
		SELECT q.%s, q.%s, q.%s, q.%s, q.%s, 
		       q.%s, q.%s, q.%s, q.%s, q.%s,
		       m.%s as %s
		FROM %s q
		LEFT JOIN %s m ON q.%s = m.%s
	`,
		getSafeColumnName("id"),
		getSafeColumnName("title"),
		getSafeColumnName("description"),
		getSafeColumnName("type"),
		getSafeColumnName("metadata_id"),
		getSafeColumnName("config"),
		getSafeColumnName("sql"),
		getSafeColumnName("created_by"),
		getSafeColumnName("created_at"),
		getSafeColumnName("updated_at"),
		getSafeColumnName("name"),
		getSafeColumnName("metadata_name"),
		safeQueriesTable,
		safeMetadataTable,
		getSafeColumnName("metadata_id"),
		getSafeColumnName("id"),
	)

	// 添加WHERE条件
	if len(whereConditions) > 0 {
		baseQuery += " WHERE " + strings.Join(whereConditions, " AND ")
	}

	// 添加排序和分页
	baseQuery += fmt.Sprintf(" ORDER BY q.%s DESC", getSafeColumnName("created_at"))

	// 获取总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s q", safeQueriesTable)
	if len(whereConditions) > 0 {
		countQuery += " WHERE " + strings.Join(whereConditions, " AND ")
	}

	var total int64
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count queries: %v", err)
	}

	// 添加分页
	offset := (req.Page - 1) * req.PageSize
	baseQuery += " LIMIT ? OFFSET ?"
	args = append(args, req.PageSize, offset)

	// 执行查询
	rows, err := r.db.Query(baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list queries: %v", err)
	}
	defer rows.Close()

	var items []model.QueryWithMetadata
	for rows.Next() {
		var item model.QueryWithMetadata
		var createdAt, updatedAt time.Time

		err := rows.Scan(
			&item.ID,
			&item.Title,
			&item.Description,
			&item.Type,
			&item.MetadataID,
			&item.Config,
			&item.SQL,
			&item.CreatedBy,
			&createdAt,
			&updatedAt,
			&item.MetadataName,
		)

		if err != nil {
			log.Printf("Failed to scan query row: %v", err)
			continue
		}

		item.CreatedAt = createdAt
		item.UpdatedAt = updatedAt

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row scanning error: %v", err)
	}

	return &model.QueryListResponse{
		Items: items,
		Total: total,
	}, nil
}

// Delete 删除查询
func (r *QueryRepository) Delete(id int64) error {
	safeTable := getSafeTableName()
	querySQL := fmt.Sprintf("DELETE FROM %s WHERE %s = ?", safeTable, getSafeColumnName("id"))

	result, err := r.db.Exec(querySQL, id)
	if err != nil {
		return fmt.Errorf("failed to delete query: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("query not found")
	}

	return nil
}

// CreateExecutionHistory 创建执行历史记录
func (r *QueryRepository) CreateExecutionHistory(history *QueryExecutionHistory) error {
	history.ExecutedAt = time.Now()

	safeTable := quoteIdentifier("query_execution_history", "mysql")
	querySQL := fmt.Sprintf(`
		INSERT INTO %s 
		(%s, %s, %s, %s, %s, %s, %s, %s)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`,
		safeTable,
		getSafeColumnName("query_id"),
		getSafeColumnName("executed_by"),
		getSafeColumnName("sql"),
		getSafeColumnName("execution_time_ms"),
		getSafeColumnName("result_count"),
		getSafeColumnName("status"),
		getSafeColumnName("error_message"),
		getSafeColumnName("executed_at"),
	)

	_, err := r.db.Exec(querySQL,
		history.QueryID,
		history.ExecutedBy,
		history.SQL,
		history.ExecutionTimeMs,
		history.ResultCount,
		history.Status,
		history.ErrorMessage,
		history.ExecutedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create execution history: %v", err)
	}

	return nil
}

// QueryExecutionHistory 查询执行历史
type QueryExecutionHistory struct {
	ID              int64     `json:"id"`
	QueryID         int64     `json:"query_id"`
	ExecutedBy      int64     `json:"executed_by"`
	SQL             string    `json:"sql"`
	ExecutionTimeMs int64     `json:"execution_time_ms"`
	ResultCount     int64     `json:"result_count"`
	Status          string    `json:"status"`
	ErrorMessage    string    `json:"error_message"`
	ExecutedAt      time.Time `json:"executed_at"`
}
