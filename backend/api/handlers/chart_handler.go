package handlers

import (
	"openboard-trae/models"
	"openboard-trae/services"
	"openboard-trae/utils"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// ChartHandler 图表处理器
type ChartHandler struct {
	chartService *services.ChartService
}

// NewChartHandler 创建图表处理器实例
func NewChartHandler(chartService *services.ChartService) *ChartHandler {
	return &ChartHandler{
		chartService: chartService,
	}
}

// BatchCreateChartsRequest 批量创建图表请求
type BatchCreateChartsRequest struct {
	Charts []models.CreateChartRequest `json:"charts" binding:"required,dive"`
}

// BatchUpdateChartsRequest 批量更新图表请求
type BatchUpdateChartsRequest struct {
	Updates []struct {
		ID      uint                    `json:"id" binding:"required"`
		Updates models.UpdateChartRequest `json:"updates" binding:"required"`
	} `json:"updates" binding:"required,dive"`
}

// BatchDeleteChartsRequest 批量删除图表请求
type BatchDeleteChartsRequest struct {
	IDs []uint `json:"ids" binding:"required,min=1"`
}

// CreateChart 创建图表
// @Summary 创建新图表
// @Description 根据提供的信息创建一个新的图表
// @Tags 图表管理
// @Accept json
// @Produce json
// @Param chart body models.CreateChartRequest true "图表信息"
// @Success 200 {object} models.Chart
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /charts [post]
func (h *ChartHandler) CreateChart(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 绑定请求体
	var req models.CreateChartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": err.Error()})
		return
	}

	// 创建图表
	chart, err := h.chartService.CreateChart(&req, userID.(uint))
	if err != nil {
		utils.BusinessLogicError(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, chart)
}

// GetChart 获取图表详情
// @Summary 获取图表详情
// @Description 根据图表ID获取图表详细信息
// @Tags 图表管理
// @Produce json
// @Param id path int true "图表ID"
// @Success 200 {object} models.Chart
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /charts/{id} [get]
func (h *ChartHandler) GetChart(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取图表ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的图表ID", nil)
		return
	}

	// 获取图表
	chart, err := h.chartService.GetChartByID(uint(id), userID.(uint))
	if err != nil {
		if err.Error() == "图表不存在" {
			utils.NotFoundError(c, "图表", c.Param("id"))
		} else if err.Error() == "无权访问此图表" {
			utils.ForbiddenError(c, err.Error())
		} else {
			utils.InternalServerError(c, err)
		}
		return
	}

	utils.SuccessResponse(c, chart)
}

// ListCharts 获取图表列表
// @Summary 获取图表列表
// @Description 获取用户可访问的图表列表
// @Tags 图表管理
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Param search query string false "搜索关键词"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /charts [get]
func (h *ChartHandler) ListCharts(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 解析分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	search := c.Query("search")

	// 获取图表列表
	charts, total, err := h.chartService.ListCharts(userID.(uint), page, pageSize, search)
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.PaginationResponse(c, charts, total, page, pageSize)
}

// UpdateChart 更新图表
// @Summary 更新图表
// @Description 根据图表ID更新图表信息
// @Tags 图表管理
// @Accept json
// @Produce json
// @Param id path int true "图表ID"
// @Param chart body models.UpdateChartRequest true "图表信息"
// @Success 200 {object} models.Chart
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /charts/{id} [put]
func (h *ChartHandler) UpdateChart(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取图表ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的图表ID", nil)
		return
	}

	// 绑定请求体
	var req models.UpdateChartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": err.Error()})
		return
	}

	// 更新图表
	chart, err := h.chartService.UpdateChart(uint(id), &req, userID.(uint))
	if err != nil {
		if err.Error() == "图表不存在" {
			utils.NotFoundError(c, "图表", c.Param("id"))
		} else if err.Error() == "无权修改此图表" {
			utils.ForbiddenError(c, err.Error())
		} else {
			utils.BusinessLogicError(c, err.Error(), nil)
		}
		return
	}

	utils.SuccessResponse(c, chart)
}

// DeleteChart 删除图表
// @Summary 删除图表
// @Description 根据图表ID删除图表
// @Tags 图表管理
// @Produce json
// @Param id path int true "图表ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /charts/{id} [delete]
func (h *ChartHandler) DeleteChart(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取图表ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的图表ID", nil)
		return
	}

	// 删除图表
	err = h.chartService.DeleteChart(uint(id), userID.(uint))
	if err != nil {
		if err.Error() == "图表不存在" {
			utils.NotFoundError(c, "图表", c.Param("id"))
		} else if err.Error() == "无权删除此图表" {
			utils.ForbiddenError(c, err.Error())
		} else {
			utils.InternalServerError(c, err)
		}
		return
	}

	utils.SuccessResponseWithMessage(c, nil, "图表删除成功")
}

// BatchCreateCharts 批量创建图表
// @Summary 批量创建图表
// @Description 批量创建多个图表
// @Tags 图表管理
// @Accept json
// @Produce json
// @Param charts body BatchCreateChartsRequest true "图表列表"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /charts/batch [post]
func (h *ChartHandler) BatchCreateCharts(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 绑定请求体
	var req BatchCreateChartsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": "请求参数无效: " + err.Error()})
		return
	}

	// 限制批量创建的数量
	if len(req.Charts) > 100 {
		utils.BadRequestError(c, "INVALID_PARAMETER", "批量创建数量不能超过100个", nil)
		return
	}

	// 批量创建图表
	charts, err := h.chartService.BatchCreateCharts(req.Charts, userID.(uint))
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.SuccessResponse(c, gin.H{"data": charts, "count": len(charts)})
}

// BatchUpdateCharts 批量更新图表
// @Summary 批量更新图表
// @Description 批量更新多个图表
// @Tags 图表管理
// @Accept json
// @Produce json
// @Param charts body BatchUpdateChartsRequest true "图表更新列表"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /charts/batch [put]
func (h *ChartHandler) BatchUpdateCharts(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 绑定请求体
	var req BatchUpdateChartsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": "请求参数无效: " + err.Error()})
		return
	}

	// 限制批量更新的数量
	if len(req.Updates) > 50 {
		utils.BadRequestError(c, "INVALID_PARAMETER", "批量更新数量不能超过50个", nil)
		return
	}

	// 构建更新映射
	updatesMap := make(map[uint]models.UpdateChartRequest)
	for _, update := range req.Updates {
		updatesMap[update.ID] = update.Updates
	}

	// 批量更新图表
	updatedCharts, err := h.chartService.BatchUpdateCharts(updatesMap, userID.(uint))
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.SuccessResponse(c, gin.H{"data": updatedCharts, "count": len(updatedCharts)})
}

// BatchDeleteCharts 批量删除图表
// @Summary 批量删除图表
// @Description 批量删除多个图表
// @Tags 图表管理
// @Accept json
// @Produce json
// @Param ids body BatchDeleteChartsRequest true "图表ID列表"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /charts/batch [delete]
func (h *ChartHandler) BatchDeleteCharts(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 绑定请求体
	var req BatchDeleteChartsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": "请求参数无效: " + err.Error()})
		return
	}

	// 限制批量删除的数量
	if len(req.IDs) > 100 {
		utils.BadRequestError(c, "INVALID_PARAMETER", "批量删除数量不能超过100个", nil)
		return
	}

	// 批量删除图表
	successCount, err := h.chartService.BatchDeleteCharts(req.IDs, userID.(uint))
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.SuccessResponse(c, gin.H{
		"message":       "批量删除图表完成",
		"success_count": successCount,
		"total_count":   len(req.IDs),
	})
}

// GetChartsByIds 根据ID列表获取图表
// @Summary 批量获取图表
// @Description 根据ID列表批量获取图表
// @Tags 图表管理
// @Produce json
// @Param ids query string true "图表ID列表，逗号分隔"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /charts/batch [get]
func (h *ChartHandler) GetChartsByIds(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取ID列表
	idsStr := c.Query("ids")
	if idsStr == "" {
		utils.BadRequestError(c, "INVALID_PARAMETER", "缺少ID列表参数", nil)
		return
	}

	// 解析ID列表
	var ids []uint
	for _, idStr := range strings.Split(idsStr, ",") {
		id, err := strconv.ParseUint(strings.TrimSpace(idStr), 10, 32)
		if err != nil {
			utils.BadRequestError(c, "INVALID_PARAMETER", "无效的ID格式", nil)
			return
		}
		ids = append(ids, uint(id))
	}

	// 限制批量获取的数量
	if len(ids) > 100 {
		utils.BadRequestError(c, "INVALID_PARAMETER", "批量获取数量不能超过100个", nil)
		return
	}

	// 批量获取图表
	charts, err := h.chartService.GetChartsByIds(ids, userID.(uint))
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.SuccessResponse(c, gin.H{"data": charts, "count": len(charts)})
}

// ExecuteChartQuery 执行图表查询
// @Summary 执行图表查询
// @Description 获取图表数据
// @Tags 图表管理
// @Produce json
// @Param id path int true "图表ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /charts/{id}/data [get]
func (h *ChartHandler) ExecuteChartQuery(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取图表ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的图表ID", nil)
		return
	}

	// 执行查询
	result, err := h.chartService.ExecuteChartQuery(uint(id), userID.(uint))
	if err != nil {
		if err.Error() == "图表不存在" {
			utils.NotFoundError(c, "图表", c.Param("id"))
		} else if err.Error() == "无权访问此图表" {
			utils.ForbiddenError(c, err.Error())
		} else {
			utils.InternalServerError(c, err)
		}
		return
	}

	utils.SuccessResponse(c, result)
}