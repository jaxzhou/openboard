package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"openboard-trae/services"
	"openboard-trae/utils"
)

// MetadataHandler 元数据处理器
type MetadataHandler struct {
	metadataService *services.MetadataService
}

// NewMetadataHandler 创建新的元数据处理器
func NewMetadataHandler(metadataService *services.MetadataService) *MetadataHandler {
	return &MetadataHandler{
		metadataService: metadataService,
	}
}

// RegisterRoutes 注册路由
func (h *MetadataHandler) RegisterRoutes(router *gin.RouterGroup) {
	metadata := router.Group("/metadata")
	{
		// 扫描相关路由
		metadata.POST("/scan/:datasourceId", h.StartScan)
		metadata.GET("/scan/:datasourceId/tasks", h.GetScanTasks)
		metadata.GET("/scan/task/:taskId", h.GetScanTask)

		// 元数据查询路由
		metadata.GET("/tables/:datasourceId", h.GetTables)
		metadata.GET("/columns/:tableId", h.GetColumns)
	}
}

// StartScan 开始元数据扫描
// @Summary 开始元数据扫描
// @Description 为指定数据源创建元数据扫描任务
// @Tags metadata
// @Accept json
// @Produce json
// @Param datasourceId path int true "数据源ID"
// @Success 200 {object} utils.Response{data=models.MetadataScanTask}
// @Failure 400 {object} utils.Response{error=string}
// @Failure 500 {object} utils.Response{error=string}
// @Router /metadata/scan/{datasourceId} [post]
func (h *MetadataHandler) StartScan(c *gin.Context) {
	// 获取数据源ID
	datasourceIdStr := c.Param("datasourceId")
	datasourceId, err := strconv.ParseUint(datasourceIdStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的数据源ID"})
		return
	}

	// 创建扫描任务
	task, err := h.metadataService.ScanMetadataTask(uint(datasourceId))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	utils.SuccessResponse(c, task)
}

// GetScanTasks 获取扫描任务列表
// @Summary 获取扫描任务列表
// @Description 获取指定数据源的元数据扫描任务列表
// @Tags metadata
// @Accept json
// @Produce json
// @Param datasourceId path int true "数据源ID"
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页大小" default(10)
// @Success 200 {object} utils.Response{data=object{tasks=[]models.MetadataScanTask,total=int64}}
// @Failure 400 {object} utils.Response{error=string}
// @Failure 500 {object} utils.Response{error=string}
// @Router /metadata/scan/{datasourceId}/tasks [get]
func (h *MetadataHandler) GetScanTasks(c *gin.Context) {
	// 获取数据源ID
	datasourceIdStr := c.Param("datasourceId")
	datasourceId, err := strconv.ParseUint(datasourceIdStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的数据源ID"})
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// 参数验证
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 获取任务列表
	tasks, total, err := h.metadataService.GetScanTasks(uint(datasourceId), page, pageSize)
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.SuccessResponse(c, gin.H{
		"tasks": tasks,
		"total": total,
	})
}

// GetScanTask 获取扫描任务详情
// @Summary 获取扫描任务详情
// @Description 根据任务ID获取扫描任务的详细信息
// @Tags metadata
// @Accept json
// @Produce json
// @Param taskId path int true "任务ID"
// @Success 200 {object} utils.Response{data=models.MetadataScanTask}
// @Failure 400 {object} utils.Response{error=string}
// @Failure 404 {object} utils.Response{error=string}
// @Failure 500 {object} utils.Response{error=string}
// @Router /metadata/scan/task/{taskId} [get]
func (h *MetadataHandler) GetScanTask(c *gin.Context) {
	// 获取任务ID
	taskIdStr := c.Param("taskId")
	taskId, err := strconv.ParseUint(taskIdStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	// 获取任务详情
	task, err := h.metadataService.GetScanTask(uint(taskId))
	if err != nil {
		utils.NotFoundError(c, "scan_task", strconv.FormatUint(taskId, 10))
		return
	}

	utils.SuccessResponse(c, task)
}

// GetTables 获取数据源的表列表
// @Summary 获取数据源的表列表
// @Description 获取指定数据源的表信息列表
// @Tags metadata
// @Accept json
// @Produce json
// @Param datasourceId path int true "数据源ID"
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页大小" default(20)
// @Success 200 {object} utils.Response{data=object{tables=[]models.DataSourceTable,total=int64}}
// @Failure 400 {object} utils.Response{error=string}
// @Failure 500 {object} utils.Response{error=string}
// @Router /metadata/tables/{datasourceId} [get]
func (h *MetadataHandler) GetTables(c *gin.Context) {
	// 获取数据源ID
	datasourceIdStr := c.Param("datasourceId")
	datasourceId, err := strconv.ParseUint(datasourceIdStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的数据源ID"})
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	// 参数验证
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// 获取表列表
	tables, total, err := h.metadataService.GetDataSourceTables(uint(datasourceId), page, pageSize)
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.SuccessResponse(c, gin.H{
		"tables": tables,
		"total":  total,
	})
}

// GetColumns 获取表的列信息
// @Summary 获取表的列信息
// @Description 根据表ID获取表的列信息列表
// @Tags metadata
// @Accept json
// @Produce json
// @Param tableId path int true "表ID"
// @Success 200 {object} utils.Response{data=[]models.DataSourceColumn}
// @Failure 400 {object} utils.Response{error=string}
// @Failure 500 {object} utils.Response{error=string}
// @Router /metadata/columns/{tableId} [get]
func (h *MetadataHandler) GetColumns(c *gin.Context) {
	// 获取表ID
	tableIdStr := c.Param("tableId")
	tableId, err := strconv.ParseUint(tableIdStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的表ID"})
		return
	}

	// 获取列信息
	columns, err := h.metadataService.GetTableColumns(uint(tableId))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": columns})
}
