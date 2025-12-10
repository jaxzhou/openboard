package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"openboard-trae/services"
)

// SQLLabHandler 处理SQL Lab相关请求
type SQLLabHandler struct {
	service *services.SQLLabService
}

// NewSQLLabHandler 创建SQL Lab处理器
func NewSQLLabHandler(service *services.SQLLabService) *SQLLabHandler {
	return &SQLLabHandler{service: service}
}

// ExecuteSQL 执行SQL查询
func (h *SQLLabHandler) ExecuteSQL(c *gin.Context) {
	// 解析请求体
	var request struct {
		DataSourceID uint                   `json:"datasource_id" binding:"required"`
		Query        string                 `json:"query" binding:"omitempty"`
		QueryParams  map[string]interface{} `json:"query_params" binding:"omitempty"`
		QueryConfig  map[string]interface{} `json:"query_config" binding:"omitempty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Invalid request data: " + err.Error()}})
		return
	}

	// 获取用户ID（暂时使用固定值，后续需要从认证中间件获取）
	userID := uint(1) // 临时用户ID

	// 生成SQL查询
	var generatedSQL string
	var err error

	// 从请求中提取datasource
	datasource, err := h.service.GetDatasourceByID(request.DataSourceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": map[string]string{"message": "Failed to get datasource: " + err.Error()}})
		return
	}

	if request.QueryConfig != nil {
		// 直接使用QueryConfig生成SQL（前端已经传递了正确的query_params）
		generatedSQL, err = h.service.GenerateSQLFromParams(datasource, request.QueryConfig)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Failed to generate SQL from query_config: " + err.Error()}})
			return
		}
	} else if request.QueryParams != nil {
		// 使用结构化查询参数生成SQL
		generatedSQL, err = h.service.GenerateSQLFromParams(datasource, request.QueryParams)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Failed to generate SQL: " + err.Error()}})
			return
		}
	} else if request.Query != "" {
		// 使用直接提供的SQL（仅用于预览，不应该在生产环境中使用）
		generatedSQL = request.Query
		// 验证查询
		if err := h.service.ValidateQuery(generatedSQL); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Query validation failed: " + err.Error()}})
			return
		}
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Either query, query_params, or query_config must be provided"}})
		return
	}

	// 执行查询
	_, err = h.service.ExecuteQuery(userID, request.DataSourceID, generatedSQL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": map[string]string{"message": "Query execution failed: " + err.Error()}})
		return
	}

	// 直接执行查询获取结果数据
	queryResults, err := h.service.ExecuteQueryForResults(datasource, generatedSQL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": map[string]string{"message": "Failed to get query results: " + err.Error()}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    queryResults,
		"message": "Query executed successfully",
	})
}

// GetQueries 获取查询列表
func (h *SQLLabHandler) GetQueries(c *gin.Context) {
	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// 获取用户ID（暂时使用固定值）
	userID := uint(1) // 临时用户ID

	// 获取查询列表
	queries, total, err := h.service.GetQueries(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": map[string]string{"message": "Failed to fetch queries: " + err.Error()}})
		return
	}

	// 前端需要直接访问data字段，所以将分页信息放在其他字段中
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    queries,
		"pagination": map[string]interface{}{
			"total":       total,
			"page":        page,
			"page_size":   pageSize,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
		"message": "Queries fetched successfully",
	})
}

// CreateQuery 创建新查询
func (h *SQLLabHandler) CreateQuery(c *gin.Context) {
	// 解析请求体
	var request struct {
		Name         string `json:"name" binding:"required"`
		DataSourceID uint   `json:"datasource_id" binding:"required"`
		Query        string `json:"query" binding:"required"`
		QueryParams  string `json:"query_params" binding:"omitempty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Invalid request data: " + err.Error()}})
		return
	}

	// 获取用户ID（暂时使用固定值）
	userID := uint(1) // 临时用户ID

	// 创建查询
	newQuery, err := h.service.CreateQuery(userID, request.Name, request.DataSourceID, request.Query, request.QueryParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": map[string]string{"message": "Failed to create query: " + err.Error()}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    newQuery,
		"message": "Query created successfully",
	})
}

// UpdateQuery 更新查询
func (h *SQLLabHandler) UpdateQuery(c *gin.Context) {
	// 获取查询ID
	queryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Invalid query ID"}})
		return
	}

	// 解析请求体
	var request struct {
		Name         string `json:"name" binding:"required"`
		DataSourceID uint   `json:"datasource_id" binding:"required"`
		Query        string `json:"query" binding:"required"`
		QueryParams  string `json:"query_params" binding:"omitempty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Invalid request data: " + err.Error()}})
		return
	}

	// 获取用户ID（暂时使用固定值）
	userID := uint(1) // 临时用户ID

	// 更新查询
	updatedQuery, err := h.service.UpdateQuery(uint(queryID), userID, request.Name, request.DataSourceID, request.Query, request.QueryParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": map[string]string{"message": "Failed to update query: " + err.Error()}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    updatedQuery,
		"message": "Query updated successfully",
	})
}

// DeleteQuery 删除查询
func (h *SQLLabHandler) DeleteQuery(c *gin.Context) {
	// 获取查询ID
	queryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Invalid query ID"}})
		return
	}

	// 获取用户ID（暂时使用固定值）
	userID := uint(1) // 临时用户ID

	// 删除查询
	err = h.service.DeleteQuery(uint(queryID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": map[string]string{"message": "Failed to delete query: " + err.Error()}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Query deleted successfully",
	})
}

// GetSQLQuery 获取单个SQL查询详情
func (h *SQLLabHandler) GetSQLQuery(c *gin.Context) {
	// 获取查询ID
	queryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Invalid query ID"}})
		return
	}

	// 获取用户ID（暂时使用固定值）
	userID := uint(1) // 临时用户ID

	// 获取查询详情
	query, err := h.service.GetQueryByID(uint(queryID), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": map[string]string{"message": "Query not found"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    query,
		"message": "Query details fetched successfully",
	})
}

// CreateSavedQuery 创建保存的查询
func (h *SQLLabHandler) CreateSavedQuery(c *gin.Context) {
	// 解析请求体
	var request struct {
		DataSourceID uint   `json:"datasource_id" binding:"required"`
		Title        string `json:"title" binding:"required,max=255"`
		Description  string `json:"description" binding:"omitempty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Invalid request data: " + err.Error()}})
		return
	}

	// 获取用户ID（暂时使用固定值）
	userID := uint(1) // 临时用户ID

	// 创建保存的查询
	savedQuery, err := h.service.CreateSavedQuery(userID, request.DataSourceID, request.Title, request.Description)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": map[string]string{"message": "Failed to create saved query: " + err.Error()}})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    savedQuery,
		"message": "Saved query created successfully",
	})
}

// GetSavedQueries 获取所有保存的查询
func (h *SQLLabHandler) GetSavedQueries(c *gin.Context) {
	// 获取用户ID（暂时使用固定值）
	userID := uint(1) // 临时用户ID

	// 获取保存的查询列表
	savedQueries, err := h.service.GetSavedQueries(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": map[string]string{"message": "Failed to get saved queries: " + err.Error()}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    savedQueries,
		"message": "Saved queries fetched successfully",
	})
}

// GetSavedQuery 获取单个保存的查询
func (h *SQLLabHandler) GetSavedQuery(c *gin.Context) {
	// 获取查询ID
	queryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Invalid query ID"}})
		return
	}

	// 获取用户ID（暂时使用固定值）
	userID := uint(1) // 临时用户ID

	// 获取保存的查询详情
	savedQuery, err := h.service.GetSavedQueryByID(uint(queryID), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": map[string]string{"message": "Saved query not found"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    savedQuery,
		"message": "Saved query details fetched successfully",
	})
}

// UpdateSavedQuery 更新保存的查询
func (h *SQLLabHandler) UpdateSavedQuery(c *gin.Context) {
	// 获取查询ID
	queryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Invalid query ID"}})
		return
	}

	// 解析请求体
	var request struct {
		DataSourceID uint   `json:"datasource_id" binding:"required"`
		Title        string `json:"title" binding:"required,max=255"`
		Description  string `json:"description" binding:"omitempty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Invalid request data: " + err.Error()}})
		return
	}

	// 获取用户ID（暂时使用固定值）
	userID := uint(1) // 临时用户ID

	// 更新保存的查询
	savedQuery, err := h.service.UpdateSavedQuery(uint(queryID), userID, request.DataSourceID, request.Title, request.Description)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": map[string]string{"message": "Failed to update saved query: " + err.Error()}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    savedQuery,
		"message": "Saved query updated successfully",
	})
}

// DeleteSavedQuery 删除保存的查询
func (h *SQLLabHandler) DeleteSavedQuery(c *gin.Context) {
	// 获取查询ID
	queryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": map[string]string{"message": "Invalid query ID"}})
		return
	}

	// 获取用户ID（暂时使用固定值）
	userID := uint(1) // 临时用户ID

	// 删除保存的查询
	err = h.service.DeleteSavedQuery(uint(queryID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": map[string]string{"message": "Failed to delete saved query: " + err.Error()}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Saved query deleted successfully",
	})
}
