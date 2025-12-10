package handlers

import (
	"openboard-trae/models"
	"openboard-trae/services"
	"openboard-trae/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// DashboardHandler 仪表板处理器
type DashboardHandler struct {
	dashboardService *services.DashboardService
}

// NewDashboardHandler 创建仪表板处理器实例
func NewDashboardHandler(dashboardService *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{
		dashboardService: dashboardService,
	}
}

// CreateDashboard 创建仪表板
// @Summary 创建新仪表板
// @Description 根据提供的信息创建一个新的仪表板
// @Tags 仪表板管理
// @Accept json
// @Produce json
// @Param dashboard body models.CreateDashboardRequest true "仪表板信息"
// @Success 200 {object} models.Dashboard
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /dashboards [post]
func (h *DashboardHandler) CreateDashboard(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 绑定请求体
	var req models.CreateDashboardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": "请求参数无效: " + err.Error()})
		return
	}

	// 创建仪表板
	dashboard, err := h.dashboardService.CreateDashboard(&req, userID.(uint))
	if err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, dashboard)
}

// GetDashboard 获取仪表板详情
// @Summary 获取仪表板详情
// @Description 根据仪表板ID获取仪表板详细信息及其部件
// @Tags 仪表板管理
// @Produce json
// @Param id path int true "仪表板ID"
// @Success 200 {object} models.Dashboard
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /dashboards/{id} [get]
func (h *DashboardHandler) GetDashboard(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取仪表板ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的仪表板ID", nil)
		return
	}

	// 获取仪表板
	dashboard, err := h.dashboardService.GetDashboardByID(uint(id), userID.(uint))
	if err != nil {
		if err.Error() == "仪表板不存在" {
			utils.NotFoundError(c, "dashboard", strconv.FormatUint(uint64(id), 10))
		} else if err.Error() == "无权访问此仪表板" {
			utils.ForbiddenError(c, err.Error())
		} else {
			utils.InternalServerError(c, err)
		}
		return
	}

	utils.SuccessResponse(c, dashboard)
}

// ListDashboards 获取仪表板列表
// @Summary 获取仪表板列表
// @Description 获取用户可访问的仪表板列表
// @Tags 仪表板管理
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Param search query string false "搜索关键词"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /dashboards [get]
func (h *DashboardHandler) ListDashboards(c *gin.Context) {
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

	// 获取仪表板列表
	dashboards, total, err := h.dashboardService.ListDashboards(userID.(uint), page, pageSize, search)
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.PaginationResponse(c, dashboards, total, page, pageSize)
}

// UpdateDashboard 更新仪表板
// @Summary 更新仪表板
// @Description 根据仪表板ID更新仪表板信息
// @Tags 仪表板管理
// @Accept json
// @Produce json
// @Param id path int true "仪表板ID"
// @Param dashboard body models.UpdateDashboardRequest true "仪表板信息"
// @Success 200 {object} models.Dashboard
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /dashboards/{id} [put]
func (h *DashboardHandler) UpdateDashboard(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取仪表板ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的仪表板ID", nil)
		return
	}

	// 绑定请求体
	var req models.UpdateDashboardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": "请求参数无效: " + err.Error()})
		return
	}

	// 更新仪表板
	dashboard, err := h.dashboardService.UpdateDashboard(uint(id), &req, userID.(uint))
	if err != nil {
		if err.Error() == "仪表板不存在" {
			utils.NotFoundError(c, "dashboard", strconv.FormatUint(uint64(id), 10))
		} else if err.Error() == "无权修改此仪表板" {
			utils.ForbiddenError(c, err.Error())
		} else {
			utils.BadRequestError(c, "VALIDATION_ERROR", err.Error(), nil)
		}
		return
	}

	utils.SuccessResponse(c, dashboard)
}

// DeleteDashboard 删除仪表板
// @Summary 删除仪表板
// @Description 根据仪表板ID删除仪表板
// @Tags 仪表板管理
// @Produce json
// @Param id path int true "仪表板ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /dashboards/{id} [delete]
func (h *DashboardHandler) DeleteDashboard(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取仪表板ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的仪表板ID", nil)
		return
	}

	// 删除仪表板
	err = h.dashboardService.DeleteDashboard(uint(id), userID.(uint))
	if err != nil {
		if err.Error() == "仪表板不存在" {
			utils.NotFoundError(c, "dashboard", strconv.FormatUint(uint64(id), 10))
		} else if err.Error() == "无权删除此仪表板" {
			utils.ForbiddenError(c, err.Error())
		} else {
			utils.InternalServerError(c, err)
		}
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "仪表板删除成功"})
}

// CreateWidget 创建部件
// @Summary 创建仪表板部件
// @Description 在指定仪表板中创建新的部件
// @Tags 仪表板部件管理
// @Accept json
// @Produce json
// @Param dashboard_id path int true "仪表板ID"
// @Param widget body models.CreateWidgetRequest true "部件信息"
// @Success 200 {object} models.Widget
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /dashboards/{dashboard_id}/widgets [post]
func (h *DashboardHandler) CreateWidget(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取仪表板ID
	dashboardID, err := strconv.ParseUint(c.Param("dashboard_id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的仪表板ID", nil)
		return
	}

	// 绑定请求体
	var req models.CreateWidgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": "请求参数无效: " + err.Error()})
		return
	}

	// 创建部件
	widget, err := h.dashboardService.CreateWidget(uint(dashboardID), &req, userID.(uint))
	if err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, widget)
}

// UpdateWidget 更新部件
// @Summary 更新仪表板部件
// @Description 更新指定仪表板中的部件信息
// @Tags 仪表板部件管理
// @Accept json
// @Produce json
// @Param dashboard_id path int true "仪表板ID"
// @Param widget_id path int true "部件ID"
// @Param widget body models.UpdateWidgetRequest true "部件信息"
// @Success 200 {object} models.Widget
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /dashboards/{dashboard_id}/widgets/{widget_id} [put]
func (h *DashboardHandler) UpdateWidget(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取并解析仪表板ID
	dashboardIDStr := c.Param("dashboard_id")
	dashboardID, err := strconv.ParseUint(dashboardIDStr, 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的仪表板ID", nil)
		return
	}

	// 获取并解析部件ID
	widgetIDStr := c.Param("widget_id")
	widgetID, err := strconv.ParseUint(widgetIDStr, 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的部件ID", nil)
		return
	}

	// 绑定请求体
	var req models.UpdateWidgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": "请求参数无效: " + err.Error()})
		return
	}

	// 更新部件
	widget, err := h.dashboardService.UpdateWidget(uint(dashboardID), uint(widgetID), &req, userID.(uint))
	if err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, widget)
}

// DeleteWidget 删除部件
// @Summary 删除仪表板部件
// @Description 删除指定仪表板中的部件
// @Tags 仪表板部件管理
// @Produce json
// @Param dashboard_id path int true "仪表板ID"
// @Param widget_id path int true "部件ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /dashboards/{dashboard_id}/widgets/{widget_id} [delete]
func (h *DashboardHandler) DeleteWidget(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取仪表板ID和部件ID
	dashboardID, err := strconv.ParseUint(c.Param("dashboard_id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的仪表板ID", nil)
		return
	}

	widgetID, err := strconv.ParseUint(c.Param("widget_id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的部件ID", nil)
		return
	}

	// 删除部件
	err = h.dashboardService.DeleteWidget(uint(dashboardID), uint(widgetID), userID.(uint))
	if err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "部件删除成功"})
}

// DuplicateDashboard 复制仪表板
// @Summary 复制仪表板
// @Description 复制现有仪表板及其所有部件
// @Tags 仪表板管理
// @Accept json
// @Produce json
// @Param id path int true "仪表板ID"
// @Param data body map[string]string true "新仪表板标题"
// @Success 200 {object} models.Dashboard
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /dashboards/{id}/duplicate [post]
func (h *DashboardHandler) DuplicateDashboard(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 获取仪表板ID
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的仪表板ID", nil)
		return
	}

	// 绑定请求体
	var req struct {
		Title string `json:"title" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "请求参数无效")
		return
	}

	// 复制仪表板
	dashboard, err := h.dashboardService.DuplicateDashboard(uint(id), userID.(uint), req.Title)
	if err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, dashboard)
}

// GetDashboardsByIdsRequest 批量获取仪表板请求结构
type GetDashboardsByIdsRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

// BatchDeleteDashboardsRequest 批量删除仪表板请求结构
type BatchDeleteDashboardsRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

// BatchUpdateDashboardsRequest 批量更新仪表板请求结构
type BatchUpdateDashboardsRequest struct {
	Updates []struct {
		ID      uint                      `json:"id" binding:"required"`
		Updates models.UpdateDashboardRequest `json:"updates" binding:"required"`
	} `json:"updates" binding:"required,dive"`
}

// BatchDuplicateDashboardsRequest 批量复制仪表板请求结构
type BatchDuplicateDashboardsRequest struct {
	Duplicates []struct {
		ID    uint   `json:"id" binding:"required"`
		Title string `json:"title" binding:"required"`
	} `json:"duplicates" binding:"required,dive"`
}

// GetDashboardsByIds 批量获取仪表板
func (h *DashboardHandler) GetDashboardsByIds(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 绑定请求体
	var req GetDashboardsByIdsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "请求参数无效")
		return
	}

	// 批量获取仪表板
	var dashboards []models.Dashboard
	var notFoundIDs []uint

	for _, id := range req.IDs {
		dashboard, err := h.dashboardService.GetDashboardByID(id, userID.(uint))
		if err != nil {
			notFoundIDs = append(notFoundIDs, id)
			continue
		}
		dashboards = append(dashboards, *dashboard)
	}

	response := gin.H{
		"dashboards":  dashboards,
		"found_count": len(dashboards),
	}

	if len(notFoundIDs) > 0 {
		response["not_found_ids"] = notFoundIDs
	}

	utils.SuccessResponse(c, response)
}

// BatchDeleteDashboards 批量删除仪表板
func (h *DashboardHandler) BatchDeleteDashboards(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 绑定请求体
	var req BatchDeleteDashboardsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "请求参数无效")
		return
	}

	// 批量删除仪表板
	var deletedIDs []uint
	var failedIDs []uint

	for _, id := range req.IDs {
		err := h.dashboardService.DeleteDashboard(id, userID.(uint))
		if err != nil {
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

	utils.SuccessResponseWithMessage(c, response, "批量删除仪表板操作已完成")
}

// BatchUpdateDashboards 批量更新仪表板
func (h *DashboardHandler) BatchUpdateDashboards(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 绑定请求体
	var req BatchUpdateDashboardsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "请求参数无效")
		return
	}

	// 批量更新仪表板
	var updatedDashboards []models.Dashboard
	var failedIDs []uint

	for _, update := range req.Updates {
		dashboard, err := h.dashboardService.UpdateDashboard(update.ID, &update.Updates, userID.(uint))
		if err != nil {
			failedIDs = append(failedIDs, update.ID)
			continue
		}
		updatedDashboards = append(updatedDashboards, *dashboard)
	}

	response := gin.H{
		"updated_count": len(updatedDashboards),
		"dashboards":    updatedDashboards,
	}

	if len(failedIDs) > 0 {
		response["failed_ids"] = failedIDs
	}

	utils.SuccessResponseWithMessage(c, response, "批量更新仪表板操作已完成")
}

// BatchDuplicateDashboards 批量复制仪表板
func (h *DashboardHandler) BatchDuplicateDashboards(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "未授权")
		return
	}

	// 绑定请求体
	var req BatchDuplicateDashboardsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "请求参数无效")
		return
	}

	// 批量复制仪表板
	var duplicatedDashboards []models.Dashboard
	var failedDuplications []struct {
		ID    uint   `json:"id"`
		Title string `json:"title"`
		Error string `json:"error"`
	}

	for _, duplication := range req.Duplicates {
		dashboard, err := h.dashboardService.DuplicateDashboard(duplication.ID, userID.(uint), duplication.Title)
		if err != nil {
			failedDuplications = append(failedDuplications, struct {
				ID    uint   `json:"id"`
				Title string `json:"title"`
				Error string `json:"error"`
			}{
				ID:    duplication.ID,
				Title: duplication.Title,
				Error: err.Error(),
			})
			continue
		}
		duplicatedDashboards = append(duplicatedDashboards, *dashboard)
	}

	response := gin.H{
		"duplicated_count": len(duplicatedDashboards),
		"dashboards":       duplicatedDashboards,
	}

	if len(failedDuplications) > 0 {
		response["failed_duplications"] = failedDuplications
	}

	utils.SuccessResponseWithMessage(c, response, "批量复制仪表板操作已完成")
}