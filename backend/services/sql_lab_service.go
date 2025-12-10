package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"openboard-trae/database"
	"openboard-trae/models"

	"gorm.io/gorm"
)

// SQLLabService 提供SQL查询相关功能
type SQLLabService struct {
	db                *gorm.DB
	connectionPool    *database.ConnectionPool
	datasourceService *DatasourceService
}

// NewSQLLabService 创建SQL Lab服务实例
func NewSQLLabService(db *gorm.DB, connectionPool *database.ConnectionPool, cacheService CacheService) *SQLLabService {
	return &SQLLabService{
		db:                db,
		connectionPool:    connectionPool,
		datasourceService: NewDatasourceService(db, connectionPool, cacheService),
	}
}

// ExecuteQuery 执行SQL查询
func (s *SQLLabService) ExecuteQuery(userID, datasourceID uint, query string) (*models.SQLQuery, error) {
	// 验证数据源是否存在
	_, err := s.datasourceService.GetDatasource(datasourceID)
	if err != nil {
		return nil, fmt.Errorf("datasource not found: %w", err)
	}

	// 创建查询记录
	sqlQuery := &models.SQLQuery{
		UserID:       userID,
		DataSourceID: datasourceID,
		Query:        query,
		Status:       "running",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 保存查询记录
	if err := s.db.Create(sqlQuery).Error; err != nil {
		return nil, fmt.Errorf("failed to save query: %w", err)
	}

	// 获取数据库连接
	dbConn, err := s.datasourceService.GetConnection(datasourceID)
	if err != nil {
		sqlQuery.Status = "error"
		sqlQuery.Error = err.Error()
		s.db.Save(sqlQuery)
		return nil, fmt.Errorf("failed to get connection: %w", err)
	}
	defer dbConn.Close()

	// 执行查询
	startTime := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second) // 5分钟超时
	defer cancel()

	rows, err := dbConn.QueryContext(ctx, query)
	if err != nil {
		sqlQuery.Status = "error"
		sqlQuery.Error = err.Error()
		sqlQuery.Runtime = time.Since(startTime).Seconds()
		s.db.Save(sqlQuery)
		return nil, fmt.Errorf("query execution failed: %w", err)
	}
	defer rows.Close()

	// 获取列信息
	columns, err := rows.ColumnTypes()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	// 处理结果
	result, err := s.processQueryResults(rows, columns)
	if err != nil {
		sqlQuery.Status = "error"
		sqlQuery.Error = err.Error()
		s.db.Save(sqlQuery)
		return nil, fmt.Errorf("failed to process results: %w", err)
	}

	// 更新查询状态
	sqlQuery.Status = "success"
	sqlQuery.Runtime = time.Since(startTime).Seconds()

	// 生成结果预览（限制长度）
	if preview, err := s.generateResultPreview(result); err == nil {
		sqlQuery.ResultPreview = preview
	}

	// 保存更新后的查询记录
	s.db.Save(sqlQuery)

	return sqlQuery, nil
}

// processQueryResults 处理查询结果
func (s *SQLLabService) processQueryResults(rows *sql.Rows, columns []*sql.ColumnType) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	// 为每一行创建一个map存储数据
	colNames := make([]string, len(columns))
	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))

	for i, col := range columns {
		colNames[i] = col.Name()
		valuePtrs[i] = &values[i]
	}

	// 限制结果行数为1000行
	rowCount := 0
	maxRows := 1000

	for rows.Next() && rowCount < maxRows {
		// 将每一行的值填充到valuePtrs中
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		row := make(map[string]interface{})
		for i, name := range colNames {
			val := values[i]
			// 处理null值和字节数组
			if val == nil {
				row[name] = nil
			} else if b, ok := val.([]byte); ok {
				// 尝试转换为字符串
				row[name] = string(b)
			} else {
				row[name] = val
			}
		}

		results = append(results, row)
		rowCount++
	}

	return results, nil
}

// generateResultPreview 生成结果预览
func (s *SQLLabService) generateResultPreview(results []map[string]interface{}) (string, error) {
	// 限制预览的行数为10行
	previewCount := 10
	if len(results) < previewCount {
		previewCount = len(results)
	}

	previewResults := results[:previewCount]
	previewJSON, err := json.Marshal(previewResults)
	if err != nil {
		return "", err
	}

	// 限制预览字符串长度为1000字符
	previewStr := string(previewJSON)
	if len(previewStr) > 1000 {
		previewStr = previewStr[:997] + "..."
	}

	return previewStr, nil
}

// GetQueries 获取查询列表
func (s *SQLLabService) GetQueries(userID uint, page, pageSize int) ([]models.SQLQuery, int64, error) {
	var queries []models.SQLQuery
	var total int64

	// 计算总数
	s.db.Model(&models.SQLQuery{}).Where("user_id = ?", userID).Count(&total)

	// 分页查询
	offset := (page - 1) * pageSize
	if err := s.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&queries).Error; err != nil {
		return nil, 0, err
	}

	return queries, total, nil
}

// GetQueryByID 根据ID获取查询
func (s *SQLLabService) GetQueryByID(queryID, userID uint) (*models.SQLQuery, error) {
	var query models.SQLQuery
	if err := s.db.Where("id = ? AND user_id = ?", queryID, userID).First(&query).Error; err != nil {
		return nil, err
	}
	return &query, nil
}

// CreateQuery 创建新查询
func (s *SQLLabService) CreateQuery(userID uint, name string, datasourceID uint, query string, queryParams string) (*models.SQLQuery, error) {
	// 验证数据源是否存在
	_, err := s.datasourceService.GetDatasource(datasourceID)
	if err != nil {
		return nil, fmt.Errorf("datasource not found: %w", err)
	}

	// 创建查询记录
	newQuery := &models.SQLQuery{
		UserID:       userID,
		DataSourceID: datasourceID,
		Name:         name,
		Query:        query,
		QueryParams:  queryParams,
		Status:       "draft",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 保存查询记录
	if err := s.db.Create(newQuery).Error; err != nil {
		return nil, fmt.Errorf("failed to save query: %w", err)
	}

	return newQuery, nil
}

// UpdateQuery 更新查询
func (s *SQLLabService) UpdateQuery(queryID, userID uint, name string, datasourceID uint, query string, queryParams string) (*models.SQLQuery, error) {
	// 查找现有查询
	existingQuery, err := s.GetQueryByID(queryID, userID)
	if err != nil {
		return nil, err
	}

	// 验证数据源是否存在
	_, err = s.datasourceService.GetDatasource(datasourceID)
	if err != nil {
		return nil, fmt.Errorf("datasource not found: %w", err)
	}

	// 更新查询记录
	existingQuery.Name = name
	existingQuery.DataSourceID = datasourceID
	existingQuery.Query = query
	existingQuery.QueryParams = queryParams
	existingQuery.UpdatedAt = time.Now()

	// 保存更新
	if err := s.db.Save(existingQuery).Error; err != nil {
		return nil, fmt.Errorf("failed to update query: %w", err)
	}

	return existingQuery, nil
}

// DeleteQuery 删除查询
func (s *SQLLabService) DeleteQuery(queryID, userID uint) error {
	// 查找现有查询
	_, err := s.GetQueryByID(queryID, userID)
	if err != nil {
		return err
	}

	// 删除查询（软删除）
	if err := s.db.Where("id = ? AND user_id = ?", queryID, userID).Delete(&models.SQLQuery{}).Error; err != nil {
		return fmt.Errorf("failed to delete query: %w", err)
	}

	return nil
}

// GetDatasourceByID 获取数据源信息
func (s *SQLLabService) GetDatasourceByID(datasourceID uint) (*models.DataSource, error) {
	return s.datasourceService.GetDatasource(datasourceID)
}

// ExecuteQueryForResults 直接执行查询并返回结果数据
func (s *SQLLabService) ExecuteQueryForResults(datasource *models.DataSource, query string) ([]map[string]interface{}, error) {
	// 获取数据库连接
	dbConn, err := s.datasourceService.GetConnection(datasource.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get connection: %w", err)
	}
	defer dbConn.Close()

	// 执行查询
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second) // 5分钟超时
	defer cancel()

	rows, err := dbConn.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query execution failed: %w", err)
	}
	defer rows.Close()

	// 获取列信息
	columns, err := rows.ColumnTypes()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	// 处理结果
	result, err := s.processQueryResults(rows, columns)
	if err != nil {
		return nil, fmt.Errorf("failed to process results: %w", err)
	}

	return result, nil
}

// GenerateSQLFromParams 从结构化查询参数生成SQL语句
func (s *SQLLabService) GenerateSQLFromParams(datasource *models.DataSource, params map[string]interface{}) (string, error) {
	// 验证必要的参数
	table, ok := params["table"].(string)
	if !ok || table == "" {
		return "", fmt.Errorf("table parameter is required")
	}

	// 构建SELECT子句
	var selectClause strings.Builder
	selectClause.WriteString("SELECT ")

	// 处理聚合字段
	aggregates, hasAggregates := params["aggregates"].([]interface{})
	groupByFields, hasGroupBy := params["group_by_fields"].([]interface{})
	selectedFields, hasSelectedFields := params["selected_fields"].([]interface{})

	if hasAggregates && len(aggregates) > 0 {
		for i, agg := range aggregates {
			if i > 0 {
				selectClause.WriteString(", ")
			}
			aggMap, ok := agg.(map[string]interface{})
			if !ok {
				continue
			}
			aggType, ok := aggMap["function"].(string)
			if !ok {
				continue
			}
			field, ok := aggMap["field"].(string)
			if !ok {
				continue
			}
			alias, ok := aggMap["alias"].(string)
			if !ok {
				alias = fmt.Sprintf("%s_%s", aggType, field)
			}

			// 安全的聚合函数名称检查
			if !isValidAggregateFunction(aggType) {
				return "", fmt.Errorf("invalid aggregate function: %s", aggType)
			}

			// 转义字段名以防止SQL注入
			escapedField := escapeIdentifier(datasource.Type, field)
			selectClause.WriteString(fmt.Sprintf("%s(%s) AS %s", strings.ToUpper(aggType), escapedField, alias))
		}

		// 添加分组字段到SELECT子句
		if hasGroupBy && len(groupByFields) > 0 {
			for _, groupField := range groupByFields {
				if fieldName, ok := groupField.(string); ok && fieldName != "" {
					selectClause.WriteString(", ")
					escapedField := escapeIdentifier(datasource.Type, fieldName)
					selectClause.WriteString(escapedField)
				}
			}
		}
	} else if hasSelectedFields && len(selectedFields) > 0 {
		// 处理普通字段选择
		var hasValidField bool
		for _, field := range selectedFields {
			if fieldName, ok := field.(string); ok && fieldName != "" {
				if hasValidField {
					selectClause.WriteString(", ")
				}
				escapedField := escapeIdentifier(datasource.Type, fieldName)
				selectClause.WriteString(escapedField)
				hasValidField = true
			}
		}
		// 如果没有有效字段，默认选择所有字段
		if !hasValidField {
			selectClause.WriteString("*")
		}
	} else {
		// 默认选择所有字段
		selectClause.WriteString("*")
	}

	// 构建FROM子句
	selectClause.WriteString(fmt.Sprintf(" FROM %s", escapeIdentifier(datasource.Type, table)))

	// 构建WHERE子句
	filters, hasFilters := params["filters"].([]interface{})
	if hasFilters && len(filters) > 0 {
		selectClause.WriteString(" WHERE ")
		for i, filter := range filters {
			if i > 0 {
				selectClause.WriteString(" AND ")
			}
			filterMap, ok := filter.(map[string]interface{})
			if !ok {
				continue
			}
			field, ok := filterMap["field"].(string)
			if !ok {
				continue
			}
			operator, ok := filterMap["operator"].(string)
			if !ok {
				continue
			}
			value, ok := filterMap["value"]
			if !ok {
				continue
			}

			// 转义字段名
			escapedField := escapeIdentifier(datasource.Type, field)

			// 构建安全的条件
			if operator == "IS NULL" || operator == "IS NOT NULL" {
				selectClause.WriteString(fmt.Sprintf("%s %s", escapedField, operator))
			} else {
				// 验证操作符
				if !isValidOperator(operator) {
					return "", fmt.Errorf("invalid operator: %s", operator)
				}

				// 根据值类型和数据库类型格式化值
				formattedValue, err := formatValueForDB(datasource.Type, value)
				if err != nil {
					return "", err
				}

				selectClause.WriteString(fmt.Sprintf("%s %s %s", escapedField, operator, formattedValue))
			}
		}
	}

	// 构建GROUP BY子句
	if hasGroupBy && len(groupByFields) > 0 {
		selectClause.WriteString(" GROUP BY ")
		for i, groupField := range groupByFields {
			if i > 0 {
				selectClause.WriteString(", ")
			}
			if fieldName, ok := groupField.(string); ok && fieldName != "" {
				escapedField := escapeIdentifier(datasource.Type, fieldName)
				selectClause.WriteString(escapedField)
			}
		}
	}

	// 构建ORDER BY子句
	sorts, hasSorts := params["sorts"].([]interface{})
	if hasSorts && len(sorts) > 0 {
		selectClause.WriteString(" ORDER BY ")
		for i, sort := range sorts {
			if i > 0 {
				selectClause.WriteString(", ")
			}
			sortMap, ok := sort.(map[string]interface{})
			if !ok {
				continue
			}
			field, ok := sortMap["field"].(string)
			if !ok {
				continue
			}
			direction, ok := sortMap["direction"].(string)
			if !ok {
				direction = "ASC" // 默认升序
			}

			// 验证排序方向
			if direction != "ASC" && direction != "DESC" {
				direction = "ASC"
			}

			// 转义字段名
			escapedField := escapeIdentifier(datasource.Type, field)
			selectClause.WriteString(fmt.Sprintf("%s %s", escapedField, direction))
		}
	}

	// 构建LIMIT子句
	limit, hasLimit := params["limit"].(float64)
	if hasLimit && limit > 0 {
		selectClause.WriteString(fmt.Sprintf(" LIMIT %d", int(limit)))
	}

	return selectClause.String(), nil
}

// 辅助函数：验证聚合函数
func isValidAggregateFunction(agg string) bool {
	validAggregates := map[string]bool{
		"COUNT": true, "SUM": true, "AVG": true, "MIN": true, "MAX": true,
		"count": true, "sum": true, "avg": true, "min": true, "max": true,
	}
	return validAggregates[agg]
}

// 辅助函数：验证操作符
func isValidOperator(op string) bool {
	validOperators := map[string]bool{
		"=": true, "!=": true, ">": true, ">=": true, "<": true, "<=": true,
		"LIKE": true, "NOT LIKE": true, "IN": true, "NOT IN": true,
		"like": true, "not like": true, "in": true, "not in": true,
	}
	return validOperators[op]
}

// 辅助函数：转义数据库标识符
func escapeIdentifier(dbType, identifier string) string {
	// 移除任何现有的引号
	identifier = strings.Trim(identifier, `"'`)

	// 根据数据库类型使用适当的引号
	switch dbType {
	case "postgres":
		return fmt.Sprintf(`"%s"`, identifier)
	case "mysql":
		return fmt.Sprintf(`%s%s%s`, "`", identifier, "`")
	default:
		// 默认使用双引号
		return fmt.Sprintf(`"%s"`, identifier)
	}
}

// 辅助函数：根据数据库类型格式化值
func formatValueForDB(dbType string, value interface{}) (string, error) {
	switch v := value.(type) {
	case string:
		// 转义字符串值中的单引号
		escapedValue := strings.ReplaceAll(v, "'", "''")
		return fmt.Sprintf("'%s'", escapedValue), nil
	case float64, int, int64:
		// 数字类型直接转换为字符串
		return fmt.Sprintf("%v", v), nil
	case bool:
		// 布尔类型根据数据库类型转换
		switch dbType {
		case "mysql":
			if v {
				return "1", nil
			}
			return "0", nil
		default:
			if v {
				return "TRUE", nil
			}
			return "FALSE", nil
		}
	case []interface{}:
		// 处理数组类型（用于IN操作符）
		if len(v) == 0 {
			return "()", nil
		}
		var values []string
		for _, item := range v {
			formattedItem, err := formatValueForDB(dbType, item)
			if err != nil {
				return "", err
			}
			values = append(values, formattedItem)
		}
		return fmt.Sprintf("(%s)", strings.Join(values, ", ")), nil
	default:
		return "", fmt.Errorf("unsupported value type: %T", value)
	}
}

// ValidateQuery 验证SQL查询语法（基本验证）
func (s *SQLLabService) ValidateQuery(query string) error {
	query = strings.TrimSpace(query)
	if query == "" {
		return fmt.Errorf("query cannot be empty")
	}

	// 基本安全检查，防止危险操作
	dangerousCommands := []string{
		"DROP DATABASE", "DROP TABLE", "DELETE FROM", "TRUNCATE", "ALTER TABLE",
		"INSERT INTO", "UPDATE", "CREATE TABLE", "CREATE DATABASE",
	}

	lowerQuery := strings.ToUpper(query)
	for _, cmd := range dangerousCommands {
		if strings.Contains(lowerQuery, cmd) {
			return fmt.Errorf("dangerous operation not allowed: %s", cmd)
		}
	}

	return nil
}

// CreateSavedQuery 创建新的保存查询
func (s *SQLLabService) CreateSavedQuery(userID, datasourceID uint, title, description string) (*models.SavedQuery, error) {
	// 验证数据源是否存在
	_, err := s.datasourceService.GetDatasource(datasourceID)
	if err != nil {
		return nil, fmt.Errorf("datasource not found: %w", err)
	}

	// 创建保存查询记录
	savedQuery := &models.SavedQuery{
		UserID:       userID,
		DataSourceID: datasourceID,
		Title:        title,
		Description:  description,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 保存到数据库
	if err := s.db.Create(savedQuery).Error; err != nil {
		return nil, fmt.Errorf("failed to save query: %w", err)
	}

	return savedQuery, nil
}

// GetSavedQueryByID 根据ID获取保存的查询
func (s *SQLLabService) GetSavedQueryByID(queryID, userID uint) (*models.SavedQuery, error) {
	var savedQuery models.SavedQuery
	if err := s.db.Where("id = ? AND user_id = ?", queryID, userID).First(&savedQuery).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("saved query not found")
		}
		return nil, fmt.Errorf("failed to get saved query: %w", err)
	}

	return &savedQuery, nil
}

// UpdateSavedQuery 更新保存的查询
func (s *SQLLabService) UpdateSavedQuery(queryID, userID, datasourceID uint, title, description string) (*models.SavedQuery, error) {
	// 获取现有查询
	savedQuery, err := s.GetSavedQueryByID(queryID, userID)
	if err != nil {
		return nil, err
	}

	// 验证数据源是否存在
	_, err = s.datasourceService.GetDatasource(datasourceID)
	if err != nil {
		return nil, fmt.Errorf("datasource not found: %w", err)
	}

	// 更新字段
	savedQuery.DataSourceID = datasourceID
	savedQuery.Title = title
	savedQuery.Description = description
	savedQuery.UpdatedAt = time.Now()

	// 保存到数据库
	if err := s.db.Save(savedQuery).Error; err != nil {
		return nil, fmt.Errorf("failed to update saved query: %w", err)
	}

	return savedQuery, nil
}

// DeleteSavedQuery 删除保存的查询
func (s *SQLLabService) DeleteSavedQuery(queryID, userID uint) error {
	// 获取现有查询
	savedQuery, err := s.GetSavedQueryByID(queryID, userID)
	if err != nil {
		return err
	}

	// 软删除查询
	if err := s.db.Delete(savedQuery).Error; err != nil {
		return fmt.Errorf("failed to delete saved query: %w", err)
	}

	return nil
}

// GetSavedQueries 获取用户的所有保存查询
func (s *SQLLabService) GetSavedQueries(userID uint) ([]models.SavedQuery, error) {
	var savedQueries []models.SavedQuery
	if err := s.db.Where("user_id = ?", userID).Order("updated_at DESC").Find(&savedQueries).Error; err != nil {
		return nil, fmt.Errorf("failed to get saved queries: %w", err)
	}

	return savedQueries, nil
}
