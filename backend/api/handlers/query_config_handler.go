package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"openboard-trae/models"
	"openboard-trae/services"
	"openboard-trae/utils"
)

// QueryConfigHandler 处理查询配置相关请求
type QueryConfigHandler struct {
	service *services.QueryConfigService
}

// NewQueryConfigHandler 创建查询配置处理器实例
func NewQueryConfigHandler(service *services.QueryConfigService) *QueryConfigHandler {
	return &QueryConfigHandler{
		service: service,
	}
}

// CreateQueryConfig 创建新的查询配置（作为saved-query的子资源）
func (h *QueryConfigHandler) CreateQueryConfig(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "需要登录认证")
		return
	}

	// 解析saved-query ID
	savedQueryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", "Invalid saved query ID", nil)
		return
	}

	// 解析请求体
	var req models.CreateQueryConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", "Invalid request data: "+err.Error(), nil)
		return
	}

	// 创建查询配置
	queryConfig, err := h.service.CreateQueryConfig(uint(savedQueryID), &req, userID.(uint))
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.SuccessResponseWithMessage(c, queryConfig, "Query config created successfully")
}

// GetQueryConfig 获取查询配置详情（作为saved-query的子资源）
func (h *QueryConfigHandler) GetQueryConfig(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "需要登录认证")
		return
	}

	// 解析saved-query ID
	savedQueryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", "Invalid saved query ID", nil)
		return
	}

	// 获取查询配置
	queryConfig, err := h.service.GetQueryConfig(uint(savedQueryID), userID.(uint))
	if err != nil {
		utils.NotFoundError(c, "查询配置", strconv.FormatUint(savedQueryID, 10))
		return
	}

	utils.SuccessResponseWithMessage(c, queryConfig, "Query config fetched successfully")
}

// UpdateQueryConfig 更新查询配置（作为saved-query的子资源）
func (h *QueryConfigHandler) UpdateQueryConfig(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "需要登录认证")
		return
	}

	// 解析saved-query ID
	savedQueryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", "Invalid saved query ID", nil)
		return
	}

	// 解析请求体
	var req models.UpdateQueryConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", "Invalid request data: "+err.Error(), nil)
		return
	}

	// 更新查询配置
	queryConfig, err := h.service.UpdateQueryConfig(uint(savedQueryID), &req, userID.(uint))
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.SuccessResponseWithMessage(c, queryConfig, "Query config updated successfully")
}

// DeleteQueryConfig 删除查询配置
func (h *QueryConfigHandler) DeleteQueryConfig(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "需要登录认证")
		return
	}

	// 解析saved-query ID
	savedQueryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestError(c, "VALIDATION_ERROR", "Invalid saved query ID", nil)
		return
	}

	// 删除查询配置
	if err := h.service.DeleteQueryConfig(uint(savedQueryID), userID.(uint)); err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "Query config deleted successfully"})
}

// ListQueryConfigs 获取查询配置列表
func (h *QueryConfigHandler) ListQueryConfigs(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedError(c, "需要登录认证")
		return
	}

	// 解析分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	search := c.DefaultQuery("search", "")

	// 获取查询配置列表
	queryConfigs, total, err := h.service.ListQueryConfigs(userID.(uint), page, pageSize, search)
	if err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.PaginationResponse(c, queryConfigs, total, page, pageSize)
}
