package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// ValidationFieldError 验证错误响应
type ValidationFieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationMiddleware 验证中间件
type ValidationMiddleware struct {
	validator *validator.Validate
}

// NewValidationMiddleware 创建验证中间件实例
func NewValidationMiddleware() *ValidationMiddleware {
	// 创建验证器实例
	v := validator.New()
	
	// 注册自定义验证规则（如果需要）
	_ = v.RegisterValidation("no_special_chars", validateNoSpecialChars)
	_ = v.RegisterValidation("valid_color", validateValidColor)
	
	return &ValidationMiddleware{
		validator: v,
	}
}

// ValidateRequest 验证请求参数中间件
func (m *ValidationMiddleware) ValidateRequest(obj interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 绑定请求参数
		if err := c.ShouldBind(obj); err != nil {
			// 处理绑定错误
			errors := m.handleValidationErrors(err)
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "请求参数无效",
				"code":  "INVALID_REQUEST",
				"details": errors,
			})
			c.Abort()
			return
		}
		
		// 验证请求参数
		if err := m.validator.Struct(obj); err != nil {
			// 处理验证错误
			errors := m.handleValidationErrors(err)
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "请求参数验证失败",
				"code":  "VALIDATION_ERROR",
				"details": errors,
			})
			c.Abort()
			return
		}
		
		// 将验证通过的对象保存到上下文中
		c.Set("validated_request", obj)
		c.Next()
	}
}

// ValidateJSON 验证JSON请求体中间件
func (m *ValidationMiddleware) ValidateJSON(obj interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 绑定JSON请求体
		if err := c.ShouldBindJSON(obj); err != nil {
			errors := m.handleValidationErrors(err)
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "JSON请求体无效",
				"code":  "INVALID_JSON",
				"details": errors,
			})
			c.Abort()
			return
		}
		
		// 验证请求参数
		if err := m.validator.Struct(obj); err != nil {
			errors := m.handleValidationErrors(err)
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "请求参数验证失败",
				"code":  "VALIDATION_ERROR",
				"details": errors,
			})
			c.Abort()
			return
		}
		
		// 将验证通过的对象保存到上下文中
		c.Set("validated_request", obj)
		c.Next()
	}
}

// handleValidationErrors 处理验证错误
func (m *ValidationMiddleware) handleValidationErrors(err error) []ValidationFieldError {
	var validationErrors []ValidationFieldError
	
	// 处理验证器错误
	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrs {
			validationErrors = append(validationErrors, ValidationFieldError{
				Field:   e.Field(),
				Message: m.getErrorMessage(e),
			})
		}
	} else {
		// 处理绑定错误等其他错误
		validationErrors = append(validationErrors, ValidationFieldError{
			Field:   "request",
			Message: err.Error(),
		})
	}
	
	return validationErrors
}

// getErrorMessage 根据验证错误获取友好错误消息
func (m *ValidationMiddleware) getErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "此字段是必需的"
	case "min":
		return "长度必须大于或等于" + e.Param()
	case "max":
		return "长度必须小于或等于" + e.Param()
	case "email":
		return "必须是有效的电子邮件地址"
	case "url":
		return "必须是有效的URL"
	case "no_special_chars":
		return "不能包含特殊字符"
	case "valid_color":
		return "必须是有效的颜色值"
	default:
		return "验证失败：" + e.Tag()
	}
}

// 自定义验证规则：不允许特殊字符
func validateNoSpecialChars(fl validator.FieldLevel) bool {
	field := fl.Field().String()
	// 只允许字母、数字和下划线
	for _, char := range field {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '_') {
			return false
		}
	}
	return true
}

// 自定义验证规则：有效的颜色值
func validateValidColor(fl validator.FieldLevel) bool {
	color := fl.Field().String()
	// 检查是否为有效的十六进制颜色或颜色名称
	if strings.HasPrefix(color, "#") {
		// 检查十六进制颜色格式
		return len(color) == 7 && isHexColor(color[1:])
	}
	
	// 检查是否为预定义颜色名称
	validColors := map[string]bool{
		"red": true, "green": true, "blue": true, "white": true, "black": true,
		"yellow": true, "purple": true, "orange": true, "gray": true, "grey": true,
	}
	return validColors[strings.ToLower(color)]
}

// isHexColor 检查字符串是否为有效的十六进制颜色值
func isHexColor(s string) bool {
	for _, char := range s {
		if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') || (char >= 'A' && char <= 'F')) {
			return false
		}
	}
	return true
}
