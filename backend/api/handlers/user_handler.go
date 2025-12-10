package handlers

import (
	"strconv"
	"openboard-trae/models"
	"openboard-trae/services"
	"openboard-trae/utils"
	"github.com/gin-gonic/gin"
)

// UserHandler 用户管理处理器
type UserHandler struct {
	authService *services.AuthService
}

// NewUserHandler 创建用户管理处理器实例
func NewUserHandler(authService *services.AuthService) *UserHandler {
	return &UserHandler{authService: authService}
}

// ListUsers 获取用户列表
func (h *UserHandler) ListUsers(c *gin.Context) {
	// 临时实现，仅返回空列表
	// 实际项目中需要在AuthService中添加获取用户列表的方法
	utils.SuccessResponse(c, []models.UserResponse{})
}

// GetUser 获取单个用户信息
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的用户ID", nil)
		return
	}

	user, err := h.authService.GetUserByID(uint(id))
	if err != nil {
		utils.NotFoundError(c, "用户", idStr)
		return
	}

	utils.SuccessResponse(c, user.ToResponse())
}

// UpdateUser 更新用户信息（管理员）
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequestError(c, "INVALID_PARAMETER", "无效的用户ID", nil)
		return
	}

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": err.Error()})
		return
	}

	// 构建更新数据
	updates := make(map[string]interface{})
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}
	if req.Role != "" {
		updates["role"] = req.Role
	}

	user, err := h.authService.UpdateUser(uint(id), updates)
	if err != nil {
		utils.BusinessLogicError(c, err.Error(), nil)
		return
	}

	utils.SuccessResponseWithMessage(c, user.ToResponse(), "用户信息更新成功")
}

// DeleteUser 删除用户
func (h *UserHandler) DeleteUser(c *gin.Context) {
	// 临时实现
	idStr := c.Param("id")
	utils.SuccessResponseWithMessage(c, gin.H{"user_id": idStr}, "用户删除成功（模拟）")
}

// BatchCreateUsersRequest 批量创建用户请求结构
type BatchCreateUsersRequest struct {
	Users []models.CreateUserRequest `json:"users" binding:"required,dive"`
}

// BatchUpdateUsersRequest 批量更新用户请求结构
type BatchUpdateUsersRequest struct {
	Updates []struct {
		ID      uint                   `json:"id" binding:"required"`
		Updates models.UpdateUserRequest `json:"updates" binding:"required"`
	} `json:"updates" binding:"required,dive"`
}

// BatchDeleteUsersRequest 批量删除用户请求结构
type BatchDeleteUsersRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

// GetUsersByIdsRequest 批量获取用户请求结构
type GetUsersByIdsRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

// BatchCreateUsers 批量创建用户
func (h *UserHandler) BatchCreateUsers(c *gin.Context) {
	var req BatchCreateUsersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": err.Error()})
		return
	}

	var createdUsers []models.UserResponse
	for _, userReq := range req.Users {
		// 创建用户
		user, err := h.authService.Register(userReq.Username, userReq.Email, userReq.Password)
		if err != nil {
			utils.BadRequestError(c, "VALIDATION_ERROR", err.Error(), nil)
			return
		}

		createdUsers = append(createdUsers, user.ToResponse())
	}

	utils.SuccessResponseWithMessage(c, gin.H{
		"created_count": len(createdUsers),
		"users":         createdUsers,
	}, "批量创建用户成功")
}

// BatchUpdateUsers 批量更新用户
func (h *UserHandler) BatchUpdateUsers(c *gin.Context) {
	var req BatchUpdateUsersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": err.Error()})
		return
	}

	var updatedUsers []models.UserResponse
	var failedUpdates []struct {
		ID    uint   `json:"id"`
		Error string `json:"error"`
	}

	for _, update := range req.Updates {
		// 检查用户是否存在
		_, err := h.authService.GetUserByID(update.ID)
		if err != nil {
			failedUpdates = append(failedUpdates, struct {
				ID    uint   `json:"id"`
				Error string `json:"error"`
			}{
				ID:    update.ID,
				Error: "用户不存在",
			})
			continue
		}

		// 构建更新数据
		updates := make(map[string]interface{})
		if update.Updates.Email != "" {
			updates["email"] = update.Updates.Email
		}
		if update.Updates.Status != "" {
			updates["status"] = update.Updates.Status
		}
		if update.Updates.Role != "" {
			updates["role"] = update.Updates.Role
		}

		user, err := h.authService.UpdateUser(update.ID, updates)
		if err != nil {
			failedUpdates = append(failedUpdates, struct {
				ID    uint   `json:"id"`
				Error string `json:"error"`
			}{
				ID:    update.ID,
				Error: err.Error(),
			})
			continue
		}

		updatedUsers = append(updatedUsers, user.ToResponse())
	}

	response := gin.H{
		"updated_count": len(updatedUsers),
		"users":         updatedUsers,
	}
	
	if len(failedUpdates) > 0 {
		response["failed_count"] = len(failedUpdates)
		response["failed_updates"] = failedUpdates
	}

	utils.SuccessResponseWithMessage(c, response, "批量更新用户完成")
}

// BatchDeleteUsers 批量删除用户
func (h *UserHandler) BatchDeleteUsers(c *gin.Context) {
	var req BatchDeleteUsersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": err.Error()})
		return
	}

	// 初始化变量
	var failedDeletes []struct {
		ID    uint   `json:"id"`
		Error string `json:"error"`
	}
	successCount := 0

	// 模拟批量删除操作
	// 实际项目中需要在AuthService中添加DeleteUser方法
	for _, userID := range req.IDs {
		// 检查用户是否存在
		_, err := h.authService.GetUserByID(userID)
		if err != nil {
			// 记录删除失败的用户ID
			failedDeletes = append(failedDeletes, struct {
				ID    uint   `json:"id"`
				Error string `json:"error"`
			}{
				ID:    userID,
				Error: "用户不存在",
			})
		} else {
			// 模拟删除成功
			successCount++
		}
	}

	// 构建响应
	response := gin.H{
		"success_count":   successCount,
		"total_count":     len(req.IDs),
		"failed_count":    len(failedDeletes),
		"failed_deletes":  failedDeletes,
	}

	utils.SuccessResponseWithMessage(c, response, "批量删除用户完成")
}

// GetUsersByIds 批量获取用户
func (h *UserHandler) GetUsersByIds(c *gin.Context) {
	var req GetUsersByIdsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": err.Error()})
		return
	}

	var users []models.UserResponse
	for _, id := range req.IDs {
		user, err := h.authService.GetUserByID(id)
		if err != nil {
			continue // 跳过不存在的用户
		}
		users = append(users, user.ToResponse())
	}

	utils.SuccessResponse(c, gin.H{
		"found_count": len(users),
		"users":      users,
	})
}