package handlers

import (
	"strings"
	"openboard-trae/api/middleware"
	"openboard-trae/models"
	"openboard-trae/services"
	"openboard-trae/utils"
	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService *services.AuthService
}

// NewAuthHandler 创建认证处理器实例
func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": err.Error()})
		return
	}

	user, token, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		utils.UnauthorizedError(c, err.Error())
		return
	}

	utils.SuccessResponseWithMessage(c, gin.H{
		"user":  user.ToResponse(),
		"token": token,
	}, "登录成功")
}

// Register 用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": err.Error()})
		return
	}

	user, err := h.authService.Register(req.Username, req.Email, req.Password)
	if err != nil {
		utils.BusinessLogicError(c, err.Error(), nil)
		return
	}

	utils.SuccessResponseWithMessage(c, gin.H{
		"user": user.ToResponse(),
	}, "注册成功")
}

// Logout 用户登出
func (h *AuthHandler) Logout(c *gin.Context) {
	// 从请求头获取令牌
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		utils.BadRequestError(c, "MISSING_TOKEN", "未提供认证令牌", nil)
		return
	}

	// 提取令牌
	parts := strings.SplitN(authHeader, " ", 2)
	if !(len(parts) == 2 && parts[0] == "Bearer") {
		utils.BadRequestError(c, "INVALID_TOKEN_FORMAT", "认证格式无效", nil)
		return
	}

	token := parts[1]

	if err := h.authService.Logout(token); err != nil {
		utils.InternalServerError(c, err)
		return
	}

	utils.SuccessResponseWithMessage(c, nil, "登出成功")
}

// GetProfile 获取用户个人资料
func (h *AuthHandler) GetProfile(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	if user == nil {
		utils.UnauthorizedError(c, "未认证")
		return
	}

	utils.SuccessResponse(c, gin.H{
		"user": user.(*models.User).ToResponse(),
	})
}

// ChangePassword 修改密码
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	if userID == 0 {
		utils.UnauthorizedError(c, "未认证")
		return
	}

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, gin.H{"details": err.Error()})
		return
	}

	if err := h.authService.ChangePassword(userID, req.OldPassword, req.NewPassword); err != nil {
		utils.BusinessLogicError(c, err.Error(), nil)
		return
	}

	utils.SuccessResponseWithMessage(c, nil, "密码修改成功")
}

// UpdateProfile 更新个人资料
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	if userID == 0 {
		utils.UnauthorizedError(c, "未认证")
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

	user, err := h.authService.UpdateUser(userID, updates)
	if err != nil {
		utils.BusinessLogicError(c, err.Error(), nil)
		return
	}

	utils.SuccessResponseWithMessage(c, gin.H{
		"user": user.ToResponse(),
	}, "资料更新成功")
}