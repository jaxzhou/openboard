package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 标准API响应结构
type Response struct {
	Success bool        `json:"success"`          // 是否成功
	Data    interface{} `json:"data,omitempty"`   // 响应数据
	Error   *ErrorInfo  `json:"error,omitempty"`  // 错误信息
	Message string      `json:"message,omitempty"` // 提示消息
	Meta    *MetaInfo   `json:"meta,omitempty"`    // 元数据
}

// ErrorInfo 错误信息结构
type ErrorInfo struct {
	Code    string      `json:"code"`             // 错误代码
	Message string      `json:"message"`          // 错误消息
	Details interface{} `json:"details,omitempty"` // 详细错误信息
}

// MetaInfo 元数据结构
type MetaInfo struct {
	Total       int64 `json:"total,omitempty"`        // 总数
	Page        int   `json:"page,omitempty"`         // 当前页码
	PageSize    int   `json:"page_size,omitempty"`    // 每页大小
	TotalPages  int   `json:"total_pages,omitempty"`  // 总页数
	Count       int   `json:"count,omitempty"`        // 当前数量
	RequestID   string `json:"request_id,omitempty"`  // 请求ID
	ExecutionTime int64 `json:"execution_time,omitempty"` // 执行时间(毫秒)
}

// 预定义错误代码
const (
	ErrCodeInvalidRequest     = "INVALID_REQUEST"     // 请求无效
	ErrCodeValidationFailed   = "VALIDATION_FAILED"   // 参数验证失败
	ErrCodeUnauthorized       = "UNAUTHORIZED"        // 未授权
	ErrCodeForbidden          = "FORBIDDEN"           // 禁止访问
	ErrCodeNotFound           = "NOT_FOUND"           // 资源不存在
	ErrCodeInternalError      = "INTERNAL_ERROR"      // 内部错误
	ErrCodeDatabaseError      = "DATABASE_ERROR"      // 数据库错误
	ErrCodeBusinessLogicError = "BUSINESS_LOGIC_ERROR" // 业务逻辑错误
	ErrCodeRateLimitExceeded  = "RATE_LIMIT_EXCEEDED" // 超出限流
	ErrCodeInvalidCredentials = "INVALID_CREDENTIALS" // 凭据无效
	ErrCodeDuplicateResource  = "DUPLICATE_RESOURCE"  // 资源重复
	ErrCodeResourceConflict   = "RESOURCE_CONFLICT"   // 资源冲突
)

// SuccessResponse 成功响应
func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}

// SuccessResponseWithMessage 带消息的成功响应
func SuccessResponseWithMessage(c *gin.Context, data interface{}, message string) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
		Message: message,
	})
}

// PaginationResponse 分页响应
func PaginationResponse(c *gin.Context, data interface{}, total int64, page, pageSize int) {
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}
	
	// 安全地获取数据数量
	count := 0
	if slice, ok := data.([]interface{}); ok {
		count = len(slice)
	} else {
		// 对于特定类型的切片，我们直接使用其原始长度
		// 不进行类型断言，避免类型转换错误
		count = -1 // 表示未知，但不影响分页功能
	}
	
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
		Meta: &MetaInfo{
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
			Count:      count,
		},
	})
}

// ErrorResponse 错误响应
func ErrorResponse(c *gin.Context, statusCode int, errCode, message string, details interface{}) {
	c.JSON(statusCode, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    errCode,
			Message: message,
			Details: details,
		},
	})
}

// BadRequestError 400错误响应
func BadRequestError(c *gin.Context, errCode, message string, details interface{}) {
	ErrorResponse(c, http.StatusBadRequest, errCode, message, details)
}

// UnauthorizedError 401错误响应
func UnauthorizedError(c *gin.Context, message string) {
	ErrorResponse(c, http.StatusUnauthorized, ErrCodeUnauthorized, message, nil)
}

// ForbiddenError 403错误响应
func ForbiddenError(c *gin.Context, message string) {
	ErrorResponse(c, http.StatusForbidden, ErrCodeForbidden, message, nil)
}

// NotFoundError 404错误响应
func NotFoundError(c *gin.Context, resourceType, resourceID string) {
	message := "资源不存在"
	if resourceType != "" && resourceID != "" {
		message = resourceType + " (ID: " + resourceID + ") 不存在"
	}
	ErrorResponse(c, http.StatusNotFound, ErrCodeNotFound, message, nil)
}

// InternalServerError 500错误响应
func InternalServerError(c *gin.Context, err error) {
	// 在生产环境中，不应该暴露详细错误信息
	errorMsg := "内部服务器错误"
	var details interface{}
	
	// 在开发环境中，可以返回详细错误
	if gin.Mode() == gin.DebugMode {
		details = err.Error()
	}
	
	ErrorResponse(c, http.StatusInternalServerError, ErrCodeInternalError, errorMsg, details)
}

// ValidationError 验证错误响应
func ValidationError(c *gin.Context, details interface{}) {
	BadRequestError(c, ErrCodeValidationFailed, "请求参数验证失败", details)
}

// RateLimitError 限流错误响应
func RateLimitError(c *gin.Context) {
	c.Header("Retry-After", "60")
	ErrorResponse(c, http.StatusTooManyRequests, ErrCodeRateLimitExceeded, "请求过于频繁，请稍后再试", nil)
}

// DatabaseError 数据库错误响应
func DatabaseError(c *gin.Context, err error) {
	// 在生产环境中，不应该暴露数据库错误详情
	message := "数据库操作失败"
	var details interface{}
	
	// 在开发环境中，可以返回详细错误
	if gin.Mode() == gin.DebugMode {
		details = err.Error()
	}
	
	ErrorResponse(c, http.StatusInternalServerError, ErrCodeDatabaseError, message, details)
}

// BusinessLogicError 业务逻辑错误响应
func BusinessLogicError(c *gin.Context, message string, details interface{}) {
	ErrorResponse(c, http.StatusBadRequest, ErrCodeBusinessLogicError, message, details)
}
