package middleware

import (
	"fmt"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"

	"openboard-trae/utils"
)

// ErrorHandlerMiddleware 错误处理中间件
type ErrorHandlerMiddleware struct{}

// NewErrorHandlerMiddleware 创建错误处理中间件实例
func NewErrorHandlerMiddleware() *ErrorHandlerMiddleware {
	return &ErrorHandlerMiddleware{}
}

// ErrorHandler 统一错误处理中间件
func (m *ErrorHandlerMiddleware) ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 处理请求
		c.Next()
		
		// 处理错误
		if len(c.Errors) > 0 {
			// 获取最后一个错误
			err := c.Errors.Last()
			m.handleError(c, err.Err)
		}
	}
}

// handleError 根据错误类型处理不同的错误
func (m *ErrorHandlerMiddleware) handleError(c *gin.Context, err error) {
	// 已经写入响应的错误不再处理
	if c.Writer.Status() > 0 {
		return
	}
	
	// 根据错误类型返回不同的响应
	switch e := err.(type) {
	case *NotFoundError:
		// 数据库记录不存在
		utils.NotFoundError(c, "记录", "")
		
	case *ValidationError:
		// 验证错误
		utils.ValidationError(c, e.Details)
		
	case *RateLimitError:
		// 限流错误
		utils.RateLimitError(c)
		
	case *AuthError:
		// 认证错误
		if e.Type == "unauthorized" {
			utils.UnauthorizedError(c, e.Message)
		} else if e.Type == "forbidden" {
			utils.ForbiddenError(c, e.Message)
		}
		
	case *BusinessError:
		// 业务逻辑错误
		utils.BusinessLogicError(c, e.Message, e.Details)
		
	default:
		// 记录堆栈信息用于调试
		if gin.Mode() == gin.DebugMode {
			fmt.Printf("[ERROR] %v\n%s\n", err, debug.Stack())
		}
		
		// 检查错误信息判断类型
		errorMsg := err.Error()
		switch {
		case errorMsg == "record not found":
			utils.NotFoundError(c, "记录", "")
			
		case errorMsg == "unauthorized" || errorMsg == "authorization required":
			utils.UnauthorizedError(c, "需要登录认证")
			
		case errorMsg == "forbidden" || errorMsg == "permission denied":
			utils.ForbiddenError(c, "没有权限执行此操作")
			
		case errorMsg == "rate limit exceeded":
			utils.RateLimitError(c)
			
		default:
			// 默认内部错误
			utils.InternalServerError(c, err)
		}
	}
}

// 自定义错误类型

// ValidationError 验证错误
type ValidationError struct {
	Message string
	Details interface{}
}

func (e *ValidationError) Error() string {
	return e.Message
}

// NewValidationError 创建验证错误
func NewValidationError(message string, details interface{}) *ValidationError {
	return &ValidationError{
		Message: message,
		Details: details,
	}
}

// RateLimitError 限流错误
type RateLimitError struct {}

func (e *RateLimitError) Error() string {
	return "rate limit exceeded"
}

// AuthError 认证错误
type AuthError struct {
	Type    string
	Message string
}

func (e *AuthError) Error() string {
	return e.Message
}

// NewAuthError 创建认证错误
func NewAuthError(authType, message string) *AuthError {
	return &AuthError{
		Type:    authType,
		Message: message,
	}
}

// BusinessError 业务逻辑错误
type BusinessError struct {
	Message string
	Details interface{}
}

func (e *BusinessError) Error() string {
	return e.Message
}

// NewBusinessError 创建业务逻辑错误
func NewBusinessError(message string, details interface{}) *BusinessError {
	return &BusinessError{
		Message: message,
		Details: details,
	}
}

// NotFoundError 资源不存在错误
type NotFoundError struct {
	ResourceType string
	ResourceID   string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s (ID: %s) 不存在", e.ResourceType, e.ResourceID)
}

// NewNotFoundError 创建资源不存在错误
func NewNotFoundError(resourceType, resourceID string) *NotFoundError {
	return &NotFoundError{
		ResourceType: resourceType,
		ResourceID:   resourceID,
	}
}

// RequestIDMiddleware 请求ID中间件
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取请求ID，如果没有则生成一个
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		
		// 设置请求ID到上下文和响应头
		c.Set("requestID", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)
		
		c.Next()
	}
}

// generateRequestID 生成请求ID（简化版本）
func generateRequestID() string {
	// 在实际项目中，可以使用更复杂的UUID生成算法
	return fmt.Sprintf("req-%d", time.Now().UnixNano())
}
