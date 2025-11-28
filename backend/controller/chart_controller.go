package controller

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ChartController 图表控制器
type ChartController struct {
	db *sql.DB
}

// NewChartController 创建图表控制器
func NewChartController(db *sql.DB) *ChartController {
	return &ChartController{db: db}
}

// ChartRequest 图表请求结构
type ChartRequest struct {
	Title         string                 `json:"title" binding:"required"`
	Description   string                 `json:"description"`
	ChartType     string                 `json:"chart_type" binding:"required"`
	QueryID       *uint64                `json:"query_id,omitempty"`
	QueryConfig   map[string]interface{} `json:"query_config"`
	FieldMappings []FieldMapping         `json:"field_mappings"`
	ChartConfig   map[string]interface{} `json:"chart_config" binding:"required"`
	IsTemplate    bool                   `json:"is_template"`
	IsPublic      bool                   `json:"is_public"`
	IsDraft       bool                   `json:"is_draft"`
	Tags          []string               `json:"tags"`
}

// FieldMapping 字段映射
type FieldMapping struct {
	Field string `json:"field"`
	Type  string `json:"type"`
}

// ChartResponse 图表响应结构
type ChartResponse struct {
	ID            uint64                 `json:"id"`
	Title         string                 `json:"title"`
	Description   string                 `json:"description"`
	ChartType     string                 `json:"chart_type"`
	QueryID       *uint64                `json:"query_id"`
	QueryConfig   map[string]interface{} `json:"query_config"`
	FieldMappings []FieldMapping         `json:"field_mappings"`
	ChartConfig   map[string]interface{} `json:"chart_config"`
	IsTemplate    bool                   `json:"is_template"`
	IsPublic      bool                   `json:"is_public"`
	IsDraft       bool                   `json:"is_draft"`
	Tags          []string               `json:"tags"`
	CreatedBy     uint64                 `json:"created_by"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// TemplateResponse 模板响应结构
type TemplateResponse struct {
	ID          uint64                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Category    string                 `json:"category"`
	ChartType   string                 `json:"chart_type"`
	Thumbnail   string                 `json:"thumbnail"`
	Config      map[string]interface{} `json:"config"`
	IsSystem    bool                   `json:"is_system"`
	UsageCount  int                    `json:"usage_count"`
	CreatedBy   uint64                 `json:"created_by"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// getUserID 获取用户ID
func (cc *ChartController) getUserID(c *gin.Context) (uint64, error) {
	userID, exists := c.Get("userID")
	if !exists {
		return 0, fmt.Errorf("用户未认证")
	}
	
	// 处理类型转换，支持 uint 和 uint64
	switch v := userID.(type) {
	case uint:
		return uint64(v), nil
	case uint64:
		return v, nil
	case int:
		return uint64(v), nil
	case int64:
		return uint64(v), nil
	default:
		return 0, fmt.Errorf("无效的用户ID类型")
	}
}

// CreateChart 创建图表
func (cc *ChartController) CreateChart(c *gin.Context) {
	var req ChartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := cc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 验证图表类型
	validTypes := []string{"line", "bar", "vertical_bar", "horizontal_bar", "pie", "scatter", "area", "radar", "gauge", "table", "kpi"}
	isValidType := false
	for _, t := range validTypes {
		if req.ChartType == t {
			isValidType = true
			break
		}
	}
	if !isValidType {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表类型"})
		return
	}

	// 处理字段映射
	var fieldMappingsJSON []byte
	if len(req.FieldMappings) > 0 {
		fieldMappingsJSON, err = json.Marshal(req.FieldMappings)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "字段映射格式错误"})
			return
		}
	} else {
		// 如果字段映射为空，使用空数组
		fieldMappingsJSON = []byte("[]")
	}

	// 处理查询配置
	var queryConfigJSON []byte
	if req.QueryConfig != nil {
		queryConfigJSON, err = json.Marshal(req.QueryConfig)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "查询配置格式错误"})
			return
		}
	} else {
		// 如果查询配置为空，使用空对象
		queryConfigJSON = []byte("{}")
	}

	// 处理图表配置
	chartConfigJSON, err := json.Marshal(req.ChartConfig)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "图表配置格式错误"})
		return
	}

	// 处理标签
	var tagsJSON []byte
	if len(req.Tags) > 0 {
		tagsJSON, err = json.Marshal(req.Tags)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "标签格式错误"})
			return
		}
	} else {
		// 如果标签为空，使用空数组
		tagsJSON = []byte("[]")
	}

	query := `INSERT INTO charts_v2 (title, description, chart_type, query_id, query_config, 
			  field_mappings, chart_config, is_template, is_public, is_draft, tags, created_by, created_at, updated_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`

	var queryID interface{}
	if req.QueryID != nil {
		queryID = *req.QueryID
	} else {
		queryID = nil
	}

	result, err := cc.db.Exec(query, req.Title, req.Description, req.ChartType,
		queryID, string(queryConfigJSON), string(fieldMappingsJSON), string(chartConfigJSON),
		req.IsTemplate, req.IsPublic, req.IsDraft, string(tagsJSON), userID)

	if err != nil {
		fmt.Printf("创建图表失败，错误详情: %v\n", err)
		fmt.Printf("SQL参数: title=%s, chart_type=%s, query_id=%v\n", req.Title, req.ChartType, queryID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建图表失败", "details": err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{
		"message": "图表创建成功",
		"id":      id,
	})
}

// GetChartList 获取图表列表
func (cc *ChartController) GetChartList(c *gin.Context) {
	userID, err := cc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 获取查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	search := c.Query("search")
	chartType := c.Query("chart_type")
	sortBy := c.DefaultQuery("sort_by", "updated_at")
	sortOrder := c.DefaultQuery("sort_order", "desc")

	offset := (page - 1) * pageSize

	// 构建查询条件
	whereConditions := []string{"(is_public = 1 OR created_by = ?)"}
	args := []interface{}{userID}

	if search != "" {
		whereConditions = append(whereConditions, "(title LIKE ? OR description LIKE ?)")
		searchPattern := "%" + search + "%"
		args = append(args, searchPattern, searchPattern)
	}

	if chartType != "" {
		whereConditions = append(whereConditions, "chart_type = ?")
		args = append(args, chartType)
	}

	whereClause := "WHERE " + strings.Join(whereConditions, " AND ")

	// 验证排序字段
	validSortFields := map[string]bool{
		"created_at": true, "updated_at": true, "title": true, "chart_type": true,
	}
	if !validSortFields[sortBy] {
		sortBy = "updated_at"
	}

	// 查询图表列表
	query := fmt.Sprintf(`
		SELECT id, title, description, chart_type, query_id, query_config, 
		       field_mappings, chart_config, is_template, is_public, is_draft, 
		       tags, created_by, created_at, updated_at
		FROM charts_v2 
		%s 
		ORDER BY %s %s 
		LIMIT ? OFFSET ?`, whereClause, sortBy, sortOrder)

	rows, err := cc.db.Query(query, append(args, pageSize, offset)...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表列表失败"})
		return
	}
	defer rows.Close()

	var charts []ChartResponse
	for rows.Next() {
		var chart ChartResponse
		var queryConfig, fieldMappings, chartConfig, tags sql.NullString

		err := rows.Scan(&chart.ID, &chart.Title, &chart.Description, &chart.ChartType,
			&chart.QueryID, &queryConfig, &fieldMappings, &chartConfig, &chart.IsTemplate,
			&chart.IsPublic, &chart.IsDraft, &tags, &chart.CreatedBy, &chart.CreatedAt, &chart.UpdatedAt)

		if err != nil {
			continue
		}

		// 解析JSON字段
		if queryConfig.Valid {
			json.Unmarshal([]byte(queryConfig.String), &chart.QueryConfig)
		}
		if fieldMappings.Valid {
			json.Unmarshal([]byte(fieldMappings.String), &chart.FieldMappings)
		}
		if chartConfig.Valid {
			json.Unmarshal([]byte(chartConfig.String), &chart.ChartConfig)
		}
		if tags.Valid {
			json.Unmarshal([]byte(tags.String), &chart.Tags)
		}

		charts = append(charts, chart)
	}

	// 获取总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM charts_v2 %s", whereClause)
	var total int
	cc.db.QueryRow(countQuery, args...).Scan(&total)

	c.JSON(http.StatusOK, gin.H{
		"charts": charts,
		"total":  total,
		"page":  page,
		"page_size": pageSize,
	})
}

// GetChart 获取图表详情
func (cc *ChartController) GetChart(c *gin.Context) {
	chartID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	userID, err := cc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	query := `SELECT id, title, description, chart_type, query_id, query_config, 
			  field_mappings, chart_config, is_template, is_public, is_draft, 
			  tags, created_by, created_at, updated_at
			  FROM charts_v2 
			  WHERE id = ? AND (is_public = 1 OR created_by = ?)`

	var chart ChartResponse
	var queryConfig, fieldMappings, chartConfig, tags sql.NullString

	err = cc.db.QueryRow(query, chartID, userID).Scan(
		&chart.ID, &chart.Title, &chart.Description, &chart.ChartType,
		&chart.QueryID, &queryConfig, &fieldMappings, &chartConfig, &chart.IsTemplate,
		&chart.IsPublic, &chart.IsDraft, &tags, &chart.CreatedBy, &chart.CreatedAt, &chart.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表详情失败"})
		}
		return
	}

	// 解析JSON字段
	if queryConfig.Valid {
		json.Unmarshal([]byte(queryConfig.String), &chart.QueryConfig)
	}
	if fieldMappings.Valid {
		json.Unmarshal([]byte(fieldMappings.String), &chart.FieldMappings)
	}
	if chartConfig.Valid {
		json.Unmarshal([]byte(chartConfig.String), &chart.ChartConfig)
	}
	if tags.Valid {
		json.Unmarshal([]byte(tags.String), &chart.Tags)
	}

	// 记录访问统计
	cc.recordUsageStats(chartID, userID, "view", "")

	c.JSON(http.StatusOK, chart)
}

// UpdateChart 更新图表
func (cc *ChartController) UpdateChart(c *gin.Context) {
	chartID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	var req ChartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := cc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 验证图表类型
	validTypes := []string{"line", "bar", "vertical_bar", "horizontal_bar", "pie", "scatter", "area", "radar", "gauge", "table", "kpi"}
	isValidType := false
	for _, t := range validTypes {
		if req.ChartType == t {
			isValidType = true
			break
		}
	}
	if !isValidType {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表类型"})
		return
	}

	// 检查权限
	var createdBy uint64
	err = cc.db.QueryRow("SELECT created_by FROM charts_v2 WHERE id = ?", chartID).Scan(&createdBy)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		return
	}

	if createdBy != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限编辑此图表"})
		return
	}

	// 处理字段映射
	var fieldMappingsJSON []byte
	if len(req.FieldMappings) > 0 {
		fieldMappingsJSON, err = json.Marshal(req.FieldMappings)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "字段映射格式错误"})
			return
		}
	} else {
		// 如果字段映射为空，使用空数组
		fieldMappingsJSON = []byte("[]")
	}

	// 处理查询配置
	var queryConfigJSON []byte
	if req.QueryConfig != nil {
		queryConfigJSON, err = json.Marshal(req.QueryConfig)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "查询配置格式错误"})
			return
		}
	} else {
		// 如果查询配置为空，使用空对象
		queryConfigJSON = []byte("{}")
	}

	// 处理图表配置
	chartConfigJSON, err := json.Marshal(req.ChartConfig)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "图表配置格式错误"})
		return
	}

	// 处理标签
	var tagsJSON []byte
	if len(req.Tags) > 0 {
		tagsJSON, err = json.Marshal(req.Tags)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "标签格式错误"})
			return
		}
	} else {
		// 如果标签为空，使用空数组
		tagsJSON = []byte("[]")
	}

	query := `UPDATE charts_v2 SET title = ?, description = ?, chart_type = ?, 
			  query_id = ?, query_config = ?, field_mappings = ?, chart_config = ?, 
			  is_template = ?, is_public = ?, is_draft = ?, tags = ?, updated_at = NOW()
			  WHERE id = ?`

	var queryID interface{}
	if req.QueryID != nil {
		queryID = *req.QueryID
	} else {
		queryID = nil
	}

	_, err = cc.db.Exec(query, req.Title, req.Description, req.ChartType,
		queryID, string(queryConfigJSON), string(fieldMappingsJSON), string(chartConfigJSON),
		req.IsTemplate, req.IsPublic, req.IsDraft, string(tagsJSON), chartID)

	if err != nil {
		fmt.Printf("更新图表失败，错误详情: %v\n", err)
		fmt.Printf("SQL参数: title=%s, chart_type=%s, query_id=%v, chart_id=%d\n", req.Title, req.ChartType, queryID, chartID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新图表失败", "details": err.Error()})
		return
	}

	// 记录编辑统计
	cc.recordUsageStats(chartID, userID, "edit", "")

	c.JSON(http.StatusOK, gin.H{"message": "图表更新成功"})
}

// DeleteChart 删除图表
func (cc *ChartController) DeleteChart(c *gin.Context) {
	chartID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	userID, err := cc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 检查权限
	var createdBy uint64
	err = cc.db.QueryRow("SELECT created_by FROM charts_v2 WHERE id = ?", chartID).Scan(&createdBy)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		return
	}

	if createdBy != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限删除此图表"})
		return
	}

	_, err = cc.db.Exec("DELETE FROM charts_v2 WHERE id = ?", chartID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除图表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "图表删除成功"})
}

// ExecuteChart 执行图表查询
func (cc *ChartController) ExecuteChart(c *gin.Context) {
	chartID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	userID, err := cc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 获取图表信息
	var queryConfig sql.NullString
	var queryID *uint64

	err = cc.db.QueryRow("SELECT query_id, query_config FROM charts_v2 WHERE id = ? AND (is_public = 1 OR created_by = ?)", 
		chartID, userID).Scan(&queryID, &queryConfig)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		return
	}

	var data []map[string]interface{}

	if queryID != nil {
		// 使用保存的查询
		// 这里需要调用查询执行逻辑，暂时返回模拟数据
		data = cc.generateMockData(chartID)
	} else if queryConfig.Valid {
		// 使用自定义查询配置
		// 这里需要解析查询配置并执行，暂时返回模拟数据
		data = cc.generateMockData(chartID)
	} else {
		// 使用模拟数据
		data = cc.generateMockData(chartID)
	}

	// 记录执行统计
	cc.recordUsageStats(chartID, userID, "execute", "")

	c.JSON(http.StatusOK, gin.H{"data": data})
}

// DuplicateChart 复制图表
func (cc *ChartController) DuplicateChart(c *gin.Context) {
	chartID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	userID, err := cc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 获取原图表信息
	query := `SELECT title, description, chart_type, query_id, query_config, 
			  field_mappings, chart_config, is_template, is_public, tags
			  FROM charts_v2 
			  WHERE id = ? AND (is_public = 1 OR created_by = ?)`

	var title, description, chartType string
	var queryID *uint64
	var queryConfig, fieldMappings, chartConfig, tags sql.NullString
	var isTemplate, isPublic bool

	err = cc.db.QueryRow(query, chartID, userID).Scan(&title, &description, &chartType,
		&queryID, &queryConfig, &fieldMappings, &chartConfig, &isTemplate, &isPublic, &tags)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		return
	}

	// 创建副本
	newTitle := title + " (副本)"
	insertQuery := `INSERT INTO charts_v2 (title, description, chart_type, query_id, query_config, 
				   field_mappings, chart_config, is_template, is_public, is_draft, tags, created_by, created_at, updated_at) 
				   VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`

	result, err := cc.db.Exec(insertQuery, newTitle, description, chartType,
		queryID, queryConfig, fieldMappings, chartConfig, false, false, false, tags, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "复制图表失败"})
		return
	}

	newID, _ := result.LastInsertId()

	// 记录复制统计
	cc.recordUsageStats(chartID, userID, "duplicate", "")

	c.JSON(http.StatusCreated, gin.H{
		"message": "图表复制成功",
		"id":      newID,
	})
}

// GetTemplates 获取图表模板
func (cc *ChartController) GetTemplates(c *gin.Context) {
	category := c.Query("category")
	chartType := c.Query("chart_type")

	// 构建查询条件
	whereConditions := []string{}
	args := []interface{}{}

	if category != "" {
		whereConditions = append(whereConditions, "category = ?")
		args = append(args, category)
	}

	if chartType != "" {
		whereConditions = append(whereConditions, "chart_type = ?")
		args = append(args, chartType)
	}

	whereClause := ""
	if len(whereConditions) > 0 {
		whereClause = "WHERE " + strings.Join(whereConditions, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT id, name, description, category, chart_type, thumbnail, 
		       config, is_system, usage_count, created_by, created_at, updated_at
		FROM chart_templates 
		%s 
		ORDER BY usage_count DESC, is_system DESC`, whereClause)

	rows, err := cc.db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取模板列表失败"})
		return
	}
	defer rows.Close()

	var templates []TemplateResponse
	for rows.Next() {
		var template TemplateResponse
		var config sql.NullString

		err := rows.Scan(&template.ID, &template.Name, &template.Description, &template.Category,
			&template.ChartType, &template.Thumbnail, &config, &template.IsSystem,
			&template.UsageCount, &template.CreatedBy, &template.CreatedAt, &template.UpdatedAt)

		if err != nil {
			continue
		}

		if config.Valid {
			json.Unmarshal([]byte(config.String), &template.Config)
		}

		templates = append(templates, template)
	}

	c.JSON(http.StatusOK, gin.H{"templates": templates})
}

// CreateFromTemplate 从模板创建图表
func (cc *ChartController) CreateFromTemplate(c *gin.Context) {
	templateID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的模板ID"})
		return
	}

	var req struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := cc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 获取模板信息
	var chartType, config string
	err = cc.db.QueryRow("SELECT chart_type, config FROM chart_templates WHERE id = ?", templateID).Scan(&chartType, &config)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "模板不存在"})
		return
	}

	// 创建图表
	query := `INSERT INTO charts_v2 (title, description, chart_type, chart_config, created_by, created_at, updated_at) 
			  VALUES (?, ?, ?, ?, ?, NOW(), NOW())`

	result, err := cc.db.Exec(query, req.Title, req.Description, chartType, config, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建图表失败"})
		return
	}

	// 更新模板使用次数
	cc.db.Exec("UPDATE chart_templates SET usage_count = usage_count + 1 WHERE id = ?", templateID)

	id, _ := result.LastInsertId()

	c.JSON(http.StatusCreated, gin.H{
		"message": "图表创建成功",
		"id":      id,
	})
}

// recordUsageStats 记录使用统计
func (cc *ChartController) recordUsageStats(chartID, userID uint64, actionType, ipAddress string) {
	query := `INSERT INTO chart_usage_stats (chart_id, user_id, action_type, ip_address, created_at) 
			  VALUES (?, ?, ?, ?, NOW())`
	cc.db.Exec(query, chartID, userID, actionType, ipAddress)
}

// generateMockData 生成模拟数据
func (cc *ChartController) generateMockData(chartID uint64) []map[string]interface{} {
	// 这里应该根据图表类型生成相应的模拟数据
	// 暂时返回通用的模拟数据
	return []map[string]interface{}{
		{"name": "一月", "value": 120},
		{"name": "二月", "value": 150},
		{"name": "三月", "value": 180},
		{"name": "四月", "value": 200},
		{"name": "五月", "value": 170},
		{"name": "六月", "value": 220},
	}
}

// AddToDashboard 添加图表到仪表盘
func (cc *ChartController) AddToDashboard(c *gin.Context) {
	chartID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	var req struct {
		DashboardID uint64 `json:"dashboard_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := cc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 检查图表权限
	var createdBy uint64
	err = cc.db.QueryRow("SELECT created_by FROM charts_v2 WHERE id = ?", chartID).Scan(&createdBy)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		return
	}

	// 检查仪表盘权限
	var dashboardCreatedBy uint64
	err = cc.db.QueryRow("SELECT created_by FROM dashboards WHERE id = ?", req.DashboardID).Scan(&dashboardCreatedBy)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "仪表盘不存在"})
		return
	}

	if dashboardCreatedBy != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限编辑此仪表盘"})
		return
	}

	// 获取图表信息
	var title, description, chartType string
	var queryID *uint64
	var queryConfig, chartConfig sql.NullString

	err = cc.db.QueryRow("SELECT title, description, chart_type, query_id, query_config, chart_config FROM charts_v2 WHERE id = ?", 
		chartID).Scan(&title, &description, &chartType, &queryID, &queryConfig, &chartConfig)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表信息失败"})
		return
	}

	// 计算位置（简单实现）
	var positionX, positionY int
	cc.db.QueryRow("SELECT COALESCE(MAX(position_x), 0) FROM charts WHERE dashboard_id = ?", req.DashboardID).Scan(&positionX)
	if positionX >= 6 {
		positionX = 0
		cc.db.QueryRow("SELECT COALESCE(MAX(position_y), 0) FROM charts WHERE dashboard_id = ?", req.DashboardID).Scan(&positionY)
		positionY++
	}

	// 添加到仪表盘
	insertQuery := `INSERT INTO charts (dashboard_id, title, description, chart_type, query_id, 
					query_config, chart_config, position_x, position_y, width, height, created_by, created_at, updated_at) 
					VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`

	_, err = cc.db.Exec(insertQuery, req.DashboardID, title, description, chartType,
		queryID, queryConfig, chartConfig, positionX, positionY, 6, 4, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "添加到仪表盘失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "图表已添加到仪表盘"})
}