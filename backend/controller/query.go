package controller

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"openboard-backend/model"
	"openboard-backend/repository"
	"openboard-backend/service"
	"openboard-backend/utils"

	"github.com/gin-gonic/gin"
)

// QueryController 查询控制器
type QueryController struct {
	queryService      *service.QueryService
	metadataService   *service.MetadataService
	datasourceService *service.DataSourceService
	queryRepo         *repository.QueryRepository
	sqlProtection     *utils.SQLInjectionProtection
}

// NewQueryController 创建查询控制器实例
func NewQueryController(db *sql.DB) *QueryController {
	return &QueryController{
		queryService:      service.NewQueryService(),
		metadataService:   service.NewMetadataService(),
		datasourceService: service.NewDataSourceService(),
		queryRepo:         repository.NewQueryRepository(db),
		sqlProtection:     utils.NewSQLInjectionProtection(),
	}
}

// CreateQuery 创建查询
func (c *QueryController) CreateQuery(ctx *gin.Context) {
	var req model.CreateQueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取用户ID
	userID := ctx.GetInt64("userID")

	// 验证元数据是否存在
	metadata, err := c.metadataService.GetMetadataByID(req.MetadataID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "metadata not found"})
		return
	}

	// 获取数据源信息
	dataSource, err := c.datasourceService.GetDataSourceByID(metadata.DataSourceID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "datasource not found"})
		return
	}

	// 构建SQL语句
	sql, err := c.queryService.BuildSQL(req.Config, metadata, dataSource.Type)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to build SQL: %v", err)})
		return
	}

	// 序列化配置
	configStr, err := c.queryService.SerializeQueryConfig(req.Config)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to serialize config"})
		return
	}

	// 创建查询记录
	query := model.Query{
		Title:       req.Title,
		Description: req.Description,
		Type:        req.Type,
		MetadataID:  req.MetadataID,
		Config:      configStr,
		SQL:         sql,
		CreatedBy:   userID,
	}

	// 保存到数据库
	err = c.queryRepo.Create(&query)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create query"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "query created successfully",
		"data":    query,
	})
}

// UpdateQuery 更新查询
func (c *QueryController) UpdateQuery(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid query id"})
		return
	}

	var req model.UpdateQueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取现有查询
	existingQuery, err := c.queryRepo.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "query not found"})
		return
	}

	// 验证元数据是否存在
	metadata, err := c.metadataService.GetMetadataByID(req.MetadataID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "metadata not found"})
		return
	}

	// 获取数据源信息
	dataSource, err := c.datasourceService.GetDataSourceByID(metadata.DataSourceID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "datasource not found"})
		return
	}

	// 构建SQL语句
	sql, err := c.queryService.BuildSQL(req.Config, metadata, dataSource.Type)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to build SQL: %v", err)})
		return
	}

	// 序列化配置
	configStr, err := c.queryService.SerializeQueryConfig(req.Config)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to serialize config"})
		return
	}

	// 更新查询记录
	existingQuery.Title = req.Title
	existingQuery.Description = req.Description
	existingQuery.Type = req.Type
	existingQuery.Config = configStr
	existingQuery.SQL = sql

	err = c.queryRepo.Update(existingQuery)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update query"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "query updated successfully",
		"data":    existingQuery,
	})
}

// GetQueryList 获取查询列表
func (c *QueryController) GetQueryList(ctx *gin.Context) {
	var req model.QueryListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := c.queryRepo.List(req)
	if err != nil {
		log.Printf("failed to get query list: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get query list"})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

// GetQueryDetail 获取查询详情
func (c *QueryController) GetQueryDetail(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid query id"})
		return
	}

	query, err := c.queryRepo.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "query not found"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": query})
}

// DeleteQuery 删除查询
func (c *QueryController) DeleteQuery(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid query id"})
		return
	}

	err = c.queryRepo.Delete(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete query"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "query deleted successfully",
		"id":      id,
	})
}

// ExecuteQuery 执行查询
func (c *QueryController) ExecuteQuery(ctx *gin.Context) {
	var req model.ExecuteQueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取用户ID
	userID := ctx.GetInt64("userID")

	// 获取元数据信息
	metadata, err := c.metadataService.GetMetadataByID(req.MetadataID)
	if err != nil {
		log.Printf("metadata not found: %v metadataID: %d", err, req.MetadataID)
		ctx.JSON(http.StatusNotFound, gin.H{"error": "metadata not found"})
		return
	}

	// 获取数据源信息
	dataSource, err := c.datasourceService.GetDataSourceByID(metadata.DataSourceID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "datasource not found"})
		return
	}

	// 构建SQL语句
	sql, err := c.queryService.BuildSQL(req.Config, metadata, dataSource.Type)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to build SQL: %v", err)})
		return
	}

	// SQL注入防护
	if err := c.sqlProtection.ValidateSQL(sql); err != nil {
		log.Printf("SQL injection detected: %v, SQL: %s", err, sql)
		ctx.JSON(http.StatusForbidden, gin.H{
			"error":   "SQL语句包含不安全的内容",
			"type":    "SQL_INJECTION_DETECTED",
			"details": err.Error(),
		})
		return
	}

	// 检查是否为SELECT查询
	if !c.sqlProtection.IsSelectQuery(sql) {
		log.Printf("Non-SELECT query attempted: %s", sql)
		ctx.JSON(http.StatusForbidden, gin.H{
			"error": "只允许执行SELECT查询",
			"type":  "INVALID_QUERY_TYPE",
		})
		return
	}

	// 清理SQL语句
	sql = c.sqlProtection.SanitizeSQL(sql)

	// 执行查询
	result, err := c.queryService.ExecuteQuery(req, metadata, dataSource)
	if err != nil {
		// 记录执行历史（失败）
		history := &repository.QueryExecutionHistory{
			QueryID:         0, // 如果是临时查询，ID为0
			ExecutedBy:      userID,
			SQL:             sql,
			ExecutionTimeMs: 0,
			ResultCount:     0,
			Status:          "error",
			ErrorMessage:    err.Error(),
		}
		c.queryRepo.CreateExecutionHistory(history)

		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 记录执行历史（成功）
	history := &repository.QueryExecutionHistory{
		QueryID:         0, // 如果是临时查询，ID为0
		ExecutedBy:      userID,
		SQL:             sql,
		ExecutionTimeMs: result.ExecutionTime,
		ResultCount:     result.Total,
		Status:          "success",
		ErrorMessage:    "",
	}
	c.queryRepo.CreateExecutionHistory(history)

	ctx.JSON(http.StatusOK, result)
}

// ValidateQuery 验证查询
func (c *QueryController) ValidateQuery(ctx *gin.Context) {
	var req model.ValidateQueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取元数据信息
	metadata, err := c.metadataService.GetMetadataByID(req.MetadataID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "metadata not found"})
		return
	}

	// 获取数据源信息
	dataSource, err := c.datasourceService.GetDataSourceByID(metadata.DataSourceID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "datasource not found"})
		return
	}

	// 构建SQL语句
	sql, err := c.queryService.BuildSQL(req.Config, metadata, dataSource.Type)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to build SQL: %v", err)})
		return
	}

	// SQL注入防护
	if err := c.sqlProtection.ValidateSQL(sql); err != nil {
		log.Printf("SQL injection detected in validation: %v, SQL: %s", err, sql)
		ctx.JSON(http.StatusForbidden, gin.H{
			"error":   "SQL语句包含不安全的内容",
			"type":    "SQL_INJECTION_DETECTED",
			"details": err.Error(),
		})
		return
	}

	// 检查是否为SELECT查询
	if !c.sqlProtection.IsSelectQuery(sql) {
		log.Printf("Non-SELECT query validation attempted: %s", sql)
		ctx.JSON(http.StatusForbidden, gin.H{
			"error": "只允许验证SELECT查询",
			"type":  "INVALID_QUERY_TYPE",
		})
		return
	}

	// 清理SQL语句
	sql = c.sqlProtection.SanitizeSQL(sql)

	// 验证查询
	response, err := c.queryService.ValidateQuery(req, metadata, dataSource)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

// BuildSQL 构建SQL语句
func (c *QueryController) BuildSQL(ctx *gin.Context) {
	var req struct {
		Config     model.QueryConfig `json:"config" binding:"required"`
		MetadataID int64             `json:"metadata_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取元数据信息
	metadata, err := c.metadataService.GetMetadataByID(req.MetadataID)
	if err != nil {

		ctx.JSON(http.StatusNotFound, gin.H{"error": "metadata not found"})
		return
	}

	// 获取数据源信息
	dataSource, err := c.datasourceService.GetDataSourceByID(metadata.DataSourceID)
	if err != nil {

		ctx.JSON(http.StatusNotFound, gin.H{"error": "datasource not found"})
		return
	}

	// 构建SQL
	sql, err := c.queryService.BuildSQL(req.Config, metadata, dataSource.Type)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"sql": sql})
}
