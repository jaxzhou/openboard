package handlers

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"openboard-trae/api/middleware"
	"openboard-trae/models"
	"openboard-trae/services"
	"openboard-trae/utils"
)

// DatasourceHandler 处理数据源相关请求
type DatasourceHandler struct {
	datasourceService *services.DatasourceService
	metadataService   *services.MetadataService
}

// NewDatasourceHandler 创建数据源处理器
func NewDatasourceHandler(service *services.DatasourceService) *DatasourceHandler {
	return &DatasourceHandler{datasourceService: service}
}

// SetMetadataService 设置元数据服务
func (h *DatasourceHandler) SetMetadataService(metadataService *services.MetadataService) {
	h.metadataService = metadataService
}

// CreateDatasource 创建数据源
func (h *DatasourceHandler) CreateDatasource(c *gin.Context) {
	var request struct {
		Name             string                 `json:"name" binding:"required"`
		Type             string                 `json:"type" binding:"required"`
		Description      string                 `json:"description"`
		Host             string                 `json:"host" binding:"required"`
		Port             interface{}            `json:"port" binding:"required"`
		Username         string                 `json:"username" binding:"required"`
		Password         string                 `json:"password"`
		Database         string                 `json:"database" binding:"required"`
		SslMode          string                 `json:"ssl_mode"`
		ConnectionParams map[string]interface{} `json:"connection_params,omitempty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		utils.ValidationError(c, "Invalid request parameters: "+err.Error())
		return
	}

	// 准备参数
	params := map[string]interface{}{
		"type":     request.Type,
		"host":     request.Host,
		"port":     request.Port,
		"username": request.Username,
		"password": request.Password,
		"database": request.Database,
		"ssl_mode": request.SslMode,
	}

	// 如果提供了connection_params，合并它
	if request.ConnectionParams != nil {
		for k, v := range request.ConnectionParams {
			params[k] = v
		}
	}

	// 生成连接URL（暂时使用JSON格式存储）
	jsonData, _ := json.Marshal(params)

	// 将Port转换为字符串
	portStr := ""
	if request.Port != nil {
		portStr = fmt.Sprintf("%v", request.Port)
	}

	// 默认ssl_mode
	sslMode := request.SslMode
	if sslMode == "" {
		sslMode = "disable"
	}

	datasource := &models.DataSource{
		Name:          request.Name,
		Type:          request.Type,
		Host:          request.Host,
		Port:          portStr,
		Username:      request.Username,
		Password:      request.Password,
		Database:      request.Database,
		SslMode:       sslMode,
		ConnectionURL: string(jsonData), // 保留字段，兼容老版本
		Description:   request.Description,
		IsActive:      true,
		CreatedBy:     middleware.GetCurrentUserID(c),
	}

	if err := h.datasourceService.CreateDatasource(datasource); err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, gin.H{"data": datasource, "message": "Datasource created successfully"})
}

// GetDatasource 获取数据源详情
func (h *DatasourceHandler) GetDatasource(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Invalid datasource ID", nil)
		return
	}

	datasource, err := h.datasourceService.GetDatasource(uint(id))
	if err != nil {
		if err.Error() == "datasource not found" {
			utils.NotFoundError(c, "datasource", strconv.FormatUint(uint64(id), 10))
		} else {
			utils.InternalServerError(c, fmt.Errorf("Failed to fetch datasource"))
		}
		return
	}

	utils.SuccessResponse(c, datasource)
}

// ListDatasources 获取数据源列表
func (h *DatasourceHandler) ListDatasources(c *gin.Context) {
	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	// 验证参数
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	datasources, total, err := h.datasourceService.ListDatasources(page, pageSize)
	if err != nil {
		utils.InternalServerError(c, fmt.Errorf("Failed to fetch datasources"))
		return
	}

	utils.PaginationResponse(c, datasources, total, page, pageSize)
}

// UpdateDatasource 更新数据源
func (h *DatasourceHandler) UpdateDatasource(c *gin.Context) {
	fmt.Printf("DEBUG: UpdateDatasource handler called\n")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Invalid datasource ID", nil)
		return
	}

	// 首先获取现有数据源信息，确保保留连接信息
	existingDatasource, err := h.datasourceService.GetDatasource(uint(id))
	if err != nil {
		utils.NotFoundError(c, "datasource", strconv.FormatUint(uint64(id), 10))
		return
	}

	var request struct {
		Name          string      `json:"name" binding:"required"`
		Type          string      `json:"type" binding:"required"`
		Description   string      `json:"description"`
		ConnectionURL string      `json:"connection_url"`
		IsActive      bool        `json:"is_active"`
		Host          string      `json:"host,omitempty"`
		Port          interface{} `json:"port,omitempty"`
		Username      string      `json:"username,omitempty"`
		Password      string      `json:"password,omitempty"`
		Database      string      `json:"database,omitempty"`
		SslMode       string      `json:"ssl_mode,omitempty"`
	}

	// 在函数作用域内声明updates变量，基于现有数据源创建
	updates := &models.DataSource{}
	*updates = *existingDatasource // 复制现有数据源的所有字段

	// 尝试绑定请求
	fmt.Printf("DEBUG: Trying to bind request\n")
	if err := c.ShouldBindJSON(&request); err != nil {
		fmt.Printf("DEBUG: Request bind failed: %v\n", err)
		utils.ValidationError(c, "Invalid request parameters: "+err.Error())
		return
	}

	fmt.Printf("DEBUG: Request bind succeeded, request=%+v\n", request)

	// 无论哪种格式，都更新基本字段
	updates.Name = request.Name
	updates.Type = request.Type
	updates.Description = request.Description
	updates.IsActive = request.IsActive

	// 检查是否有独立的连接参数（host, port等）
	if request.Host != "" && request.Port != nil && request.Database != "" {
		fmt.Printf("DEBUG: Using standalone connection parameters\n")
		// 有独立连接参数，优先使用这些参数
		portStr := fmt.Sprintf("%v", request.Port)
		fmt.Printf("DEBUG: Handler - request.Port=%v, portStr=%s\n", request.Port, portStr)

		// 默认ssl_mode
		sslMode := request.SslMode
		if sslMode == "" {
			sslMode = "disable"
		}

		// 更新连接参数
		updates.Host = request.Host
		updates.Port = portStr
		updates.Username = request.Username
		updates.Password = request.Password
		updates.Database = request.Database
		updates.SslMode = sslMode

		// 生成新的ConnectionURL
		params := map[string]interface{}{
			"type":     request.Type,
			"host":     request.Host,
			"port":     portStr,
			"username": request.Username,
			"password": request.Password,
			"database": request.Database,
			"ssl_mode": sslMode,
		}
		jsonData, err := json.Marshal(params)
		if err != nil {
			fmt.Printf("DEBUG: Error marshaling connection params: %v\n", err)
		} else {
			updates.ConnectionURL = string(jsonData)
		}
	} else if request.ConnectionURL != "" {
		fmt.Printf("DEBUG: Using ConnectionURL\n")
		// 只有ConnectionURL，使用它
		updates.ConnectionURL = request.ConnectionURL

		// 尝试从ConnectionURL解析出连接参数（为了兼容性）
		var params map[string]interface{}
		if err := json.Unmarshal([]byte(request.ConnectionURL), &params); err == nil {
			if host, ok := params["host"].(string); ok {
				updates.Host = host
			}
			if port, ok := params["port"]; ok {
				updates.Port = fmt.Sprintf("%v", port)
			}
			if username, ok := params["username"].(string); ok {
				updates.Username = username
			}
			if password, ok := params["password"].(string); ok {
				updates.Password = password
			}
			if database, ok := params["database"].(string); ok {
				updates.Database = database
			}
			if sslMode, ok := params["ssl_mode"].(string); ok {
				updates.SslMode = sslMode
			}
		}
	}

	// 调用服务层更新数据源
	fmt.Printf("DEBUG: Before calling service.UpdateDatasource, updates.Port=%s\n", updates.Port)
	err = h.datasourceService.UpdateDatasource(uint(id), updates)
	if err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", "Failed to update datasource: "+err.Error(), nil)
		return
	}

	// 获取更新后的数据
	updatedDatasource, err := h.datasourceService.GetDatasource(uint(id))
	if err != nil {
		utils.InternalServerError(c, fmt.Errorf("Failed to fetch updated datasource"))
		return
	}

	utils.SuccessResponse(c, updatedDatasource)
}

// DeleteDatasource 删除数据源
func (h *DatasourceHandler) DeleteDatasource(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Invalid datasource ID", nil)
		return
	}

	if err := h.datasourceService.DeleteDatasource(uint(id)); err != nil {
		if err.Error() == "datasource not found" {
			utils.NotFoundError(c, "datasource", strconv.FormatUint(uint64(id), 10))
		} else {
			utils.InternalServerError(c, fmt.Errorf("Failed to delete datasource"))
		}
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "Datasource deleted successfully"})
}

// TestConnection 测试数据源连接
func (h *DatasourceHandler) TestConnection(c *gin.Context) {
	// 先读取请求体
	var requestBody map[string]interface{}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		// 请求体为空或无效时，返回更友好的错误信息
		utils.ValidationError(c, "无效的请求数据，请提供正确的连接参数")
		return
	}

	// 根据请求体内容决定使用哪种方式测试连接
	if datasourceID, ok := requestBody["datasource_id"].(float64); ok {
		// 直接测试指定ID的数据源连接
		datasource, err := h.datasourceService.GetDatasource(uint(datasourceID))
		if err != nil {
			utils.BadRequestError(c, "VALIDATION_ERROR", "Failed to get datasource: "+err.Error(), nil)
			return
		}
		if err := h.datasourceService.TestConnection(datasource); err != nil {
			utils.BadRequestError(c, "VALIDATION_ERROR", "Connection failed: "+err.Error(), nil)
			return
		}
		utils.SuccessResponse(c, gin.H{"message": "Connection successful"})
		return
	}

	// 检查是否有connection_url
	if connectionURL, ok := requestBody["connection_url"].(string); ok && connectionURL != "" {
		dsType, _ := requestBody["type"].(string)
		if dsType == "" {
			utils.ValidationError(c, "数据源类型不能为空")
			return
		}
		// 使用connection_url进行测试
		datasource := &models.DataSource{Type: dsType, ConnectionURL: connectionURL}
		if err := h.datasourceService.TestConnection(datasource); err != nil {
			utils.BadRequestError(c, "VALIDATION_ERROR", "Connection failed: "+err.Error(), nil)
			return
		}
		utils.SuccessResponse(c, gin.H{"message": "Connection successful"})
		return
	}

	// 使用独立连接参数
	dsType, hasType := requestBody["type"].(string)
	host, hasHost := requestBody["host"].(string)
	username, hasUsername := requestBody["username"].(string)
	database, hasDatabase := requestBody["database"].(string)

	// 验证必需参数
	if !hasType || !hasHost || !hasUsername || !hasDatabase {
		utils.ValidationError(c, "必需参数缺失: type, host, username, database")
		return
	}

	// 处理端口参数
	portStr := ""
	if port, ok := requestBody["port"]; ok {
		portStr = fmt.Sprintf("%v", port)
	}

	// 处理ssl_mode参数
	sslMode := "disable"
	if ssl, ok := requestBody["ssl_mode"].(string); ok && ssl != "" {
		sslMode = ssl
	}

	// 处理密码参数
	password := ""
	if pwd, ok := requestBody["password"].(string); ok {
		password = pwd
	}

	// 创建数据源对象，使用新的独立字段
	datasource := &models.DataSource{
		Type:     dsType,
		Host:     host,
		Port:     portStr,
		Username: username,
		Password: password,
		Database: database,
		SslMode:  sslMode,
	}

	// 测试连接
	if err := h.datasourceService.TestConnection(datasource); err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", "Connection failed: "+err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "Connection successful"})
}

// GetTables 获取数据源中的表列表
func (h *DatasourceHandler) GetTables(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Invalid datasource ID", nil)
		return
	}

	// 从元数据表中读取数据，而不是直接查询数据库
	tables, _, err := h.metadataService.GetDataSourceTables(uint(id), 1, 1000) // 使用较大的pageSize获取所有表
	if err != nil {
		if err.Error() == "datasource not found" {
			utils.NotFoundError(c, "datasource", strconv.FormatUint(uint64(id), 10))
		} else {
			utils.InternalServerError(c, fmt.Errorf("Failed to fetch tables: %v", err))
		}
		return
	}

	// 直接返回tables，不包装在data字段中，避免data.data嵌套问题
	utils.SuccessResponse(c, tables)
}

// GetTableColumns 获取表的列信息
func (h *DatasourceHandler) GetTableColumns(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Invalid datasource ID", nil)
		return
	}

	tableName := c.Param("table")
	if tableName == "" {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Table name is required", nil)
		return
	}

	// 从元数据表获取列信息
	columns, err := h.metadataService.GetTableColumnsByName(uint(id), tableName)
	if err != nil {
		utils.InternalServerError(c, fmt.Errorf("Failed to fetch columns: %v", err))
		return
	}

	// 返回正确的格式，避免data.data嵌套
	utils.SuccessResponse(c, columns)
}

// GetTableIndexes 获取表的索引信息
func (h *DatasourceHandler) GetTableIndexes(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Invalid datasource ID", nil)
		return
	}

	tableName := c.Param("table")
	if tableName == "" {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Table name is required", nil)
		return
	}

	// 从元数据表获取索引信息
	indexes, err := h.metadataService.GetTableIndexesByName(uint(id), tableName)
	if err != nil {
		utils.InternalServerError(c, fmt.Errorf("Failed to fetch indexes: %v", err))
		return
	}

	// 返回正确的格式，避免data.data嵌套
	utils.SuccessResponse(c, indexes)
}

// GetTableForeignKeys 获取表的外键信息
func (h *DatasourceHandler) GetTableForeignKeys(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Invalid datasource ID", nil)
		return
	}

	tableName := c.Param("table")
	if tableName == "" {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Table name is required", nil)
		return
	}

	// 从元数据表获取外键信息
	foreignKeys, err := h.metadataService.GetTableForeignKeysByName(uint(id), tableName)
	if err != nil {
		utils.InternalServerError(c, fmt.Errorf("Failed to fetch foreign keys: %v", err))
		return
	}

	// 返回正确的格式，避免data.data嵌套
	utils.SuccessResponse(c, foreignKeys)
}

// GetTableMetadata 获取表的完整元数据
func (h *DatasourceHandler) GetTableMetadata(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Invalid datasource ID", nil)
		return
	}

	tableName := c.Param("table")
	if tableName == "" {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Table name is required", nil)
		return
	}

	// 使用服务层方法获取完整表元数据，包含columns、indexes、foreign keys
	metadata, err := h.datasourceService.GetTableMetadata(uint(id), tableName)
	if err != nil {
		if err.Error() == "datasource not found" {
			utils.NotFoundError(c, "datasource", strconv.FormatUint(uint64(id), 10))
		} else if err.Error() == "table not found" {
			utils.NotFoundError(c, "table", tableName)
		} else {
			utils.InternalServerError(c, fmt.Errorf("Failed to fetch table metadata: %v", err))
		}
		return
	}

	utils.SuccessResponse(c, metadata)
}

// GetSchemaMetadata 获取数据库架构元数据
func (h *DatasourceHandler) GetSchemaMetadata(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Invalid datasource ID", nil)
		return
	}

	metadata, err := h.datasourceService.GetSchemaMetadata(uint(id))
	if err != nil {
		if err.Error() == "datasource not found" {
			utils.NotFoundError(c, "datasource", strconv.FormatUint(uint64(id), 10))
		} else {
			utils.InternalServerError(c, fmt.Errorf("Failed to fetch schema metadata: %v", err))
		}
		return
	}

	utils.SuccessResponse(c, gin.H{"data": metadata})
}

// ScanMetadata 触发元数据扫描
// @Summary 触发元数据扫描
// @Description 为指定数据源触发元数据扫描任务
// @Tags datasource
// @Accept json
// @Produce json
// @Param id path int true "数据源ID"
// @Success 200 {object} utils.Response{data=models.MetadataScanTask}
// @Failure 400 {object} utils.Response{error=string}
// @Failure 404 {object} utils.Response{error=string}
// @Failure 500 {object} utils.Response{error=string}
// @Router /datasources/{id}/scan-metadata [post]
func (h *DatasourceHandler) ScanMetadata(c *gin.Context) {
	// 获取数据源ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Invalid datasource ID", nil)
		return
	}

	// 验证数据源是否存在
	_, err = h.datasourceService.GetDatasource(uint(id))
	if err != nil {
		utils.NotFoundError(c, "datasource", strconv.FormatUint(uint64(id), 10))
		return
	}

	// 检查元数据服务是否可用
	if h.metadataService == nil {
		utils.InternalServerError(c, fmt.Errorf("元数据服务未初始化"))
		return
	}

	// 触发元数据扫描
	task, err := h.metadataService.ScanMetadataTask(uint(id))
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.SuccessResponse(c, task)
}

// BatchCreateDatasourcesRequest 批量创建数据源请求结构
type BatchCreateDatasourcesRequest struct {
	Datasources []struct {
		Name             string                 `json:"name" binding:"required"`
		Type             string                 `json:"type" binding:"required"`
		Description      string                 `json:"description"`
		ConnectionParams map[string]interface{} `json:"connection_params" binding:"required"`
	} `json:"datasources" binding:"required,dive"`
}

// BatchUpdateDatasourcesRequest 批量更新数据源请求结构
type BatchUpdateDatasourcesRequest struct {
	Updates []struct {
		ID               uint                   `json:"id" binding:"required"`
		Name             string                 `json:"name" binding:"required"`
		Type             string                 `json:"type" binding:"required"`
		Description      string                 `json:"description"`
		ConnectionParams map[string]interface{} `json:"connection_params" binding:"required"`
	} `json:"updates" binding:"required,dive"`
}

// BatchDeleteDatasourcesRequest 批量删除数据源请求结构
type BatchDeleteDatasourcesRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

// GetDatasourcesByIdsRequest 批量获取数据源请求结构
type GetDatasourcesByIdsRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

// BatchCreateDatasources 批量创建数据源
func (h *DatasourceHandler) BatchCreateDatasources(c *gin.Context) {
	var req BatchCreateDatasourcesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "Invalid request parameters: "+err.Error())
		return
	}

	var createdDatasources []models.DataSource
	var failedCreations []struct {
		Name  string `json:"name"`
		Error string `json:"error"`
	}

	for _, dsReq := range req.Datasources {
		datasource := &models.DataSource{
			Name:          dsReq.Name,
			Type:          dsReq.Type,
			Description:   dsReq.Description,
			ConnectionURL: fmt.Sprintf("%v", dsReq.ConnectionParams),
		}

		if err := h.datasourceService.CreateDatasource(datasource); err != nil {
			failedCreations = append(failedCreations, struct {
				Name  string `json:"name"`
				Error string `json:"error"`
			}{
				Name:  dsReq.Name,
				Error: err.Error(),
			})
			continue
		}

		createdDatasources = append(createdDatasources, *datasource)
	}

	response := gin.H{
		"created_count": len(createdDatasources),
		"datasources":   createdDatasources,
	}

	if len(failedCreations) > 0 {
		response["failed_creations"] = failedCreations
	}

	utils.SuccessResponseWithMessage(c, response, "Batch datasource creation completed")
}

// BatchUpdateDatasources 批量更新数据源
func (h *DatasourceHandler) BatchUpdateDatasources(c *gin.Context) {
	var req BatchUpdateDatasourcesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "Invalid request parameters: "+err.Error())
		return
	}

	var updatedDatasources []models.DataSource
	var failedUpdates []struct {
		ID    uint   `json:"id"`
		Error string `json:"error"`
	}

	for _, update := range req.Updates {
		updates := &models.DataSource{
			Name:          update.Name,
			Type:          update.Type,
			Description:   update.Description,
			ConnectionURL: fmt.Sprintf("%v", update.ConnectionParams),
		}

		if err := h.datasourceService.UpdateDatasource(update.ID, updates); err != nil {
			failedUpdates = append(failedUpdates, struct {
				ID    uint   `json:"id"`
				Error string `json:"error"`
			}{
				ID:    update.ID,
				Error: err.Error(),
			})
			continue
		}

		// 获取更新后的数据
		updatedDatasource, _ := h.datasourceService.GetDatasource(update.ID)
		if updatedDatasource != nil {
			updatedDatasources = append(updatedDatasources, *updatedDatasource)
		}
	}

	response := gin.H{
		"updated_count": len(updatedDatasources),
		"datasources":   updatedDatasources,
	}

	if len(failedUpdates) > 0 {
		response["failed_updates"] = failedUpdates
	}

	utils.SuccessResponseWithMessage(c, response, "Batch datasource update completed")
}

// BatchDeleteDatasources 批量删除数据源
func (h *DatasourceHandler) BatchDeleteDatasources(c *gin.Context) {
	var req BatchDeleteDatasourcesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "Invalid request parameters: "+err.Error())
		return
	}

	var deletedIDs []uint
	var failedIDs []uint

	for _, id := range req.IDs {
		if err := h.datasourceService.DeleteDatasource(id); err != nil {
			failedIDs = append(failedIDs, id)
			continue
		}
		deletedIDs = append(deletedIDs, id)
	}

	response := gin.H{
		"deleted_count": len(deletedIDs),
		"deleted_ids":   deletedIDs,
	}

	if len(failedIDs) > 0 {
		response["failed_ids"] = failedIDs
	}

	utils.SuccessResponseWithMessage(c, response, "Batch datasource deletion completed")
}

// GetDatasourcesByIds 批量获取数据源
func (h *DatasourceHandler) GetDatasourcesByIds(c *gin.Context) {
	var req GetDatasourcesByIdsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "Invalid request parameters: "+err.Error())
		return
	}

	var datasources []models.DataSource
	var notFoundIDs []uint

	for _, id := range req.IDs {
		datasource, err := h.datasourceService.GetDatasource(id)
		if err != nil {
			notFoundIDs = append(notFoundIDs, id)
			continue
		}
		datasources = append(datasources, *datasource)
	}

	response := gin.H{
		"found_count": len(datasources),
		"datasources": datasources,
	}

	if len(notFoundIDs) > 0 {
		response["not_found_ids"] = notFoundIDs
	}

	utils.SuccessResponse(c, response)
}

// GetDatasourceScanTasks 获取数据源的扫描任务
func (h *DatasourceHandler) GetDatasourceScanTasks(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "Invalid datasource ID", nil)
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "100")) // 使用较大的pageSize获取所有任务

	// 参数验证
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 1000 {
		pageSize = 100
	}

	// 获取扫描任务列表
	tasks, _, err := h.metadataService.GetScanTasks(uint(id), page, pageSize)
	if err != nil {
		utils.InternalServerError(c, fmt.Errorf("Failed to fetch scan tasks: %v", err))
		return
	}

	// 直接返回任务列表，与前端期望的格式一致
	utils.SuccessResponse(c, tasks)
}
