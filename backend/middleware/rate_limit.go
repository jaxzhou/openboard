package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"openboard-trae/services"
)

// RateLimitMiddleware 限流中间件
type RateLimitMiddleware struct {
	rateLimitService services.RateLimitService
}

// NewRateLimitMiddleware 创建限流中间件实例
func NewRateLimitMiddleware(rateLimitService services.RateLimitService) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		rateLimitService: rateLimitService,
	}
}

// RateLimit 限流中间件函数
func (m *RateLimitMiddleware) RateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取限流键
		rateLimitKey := m.getRateLimitKey(c)
		
		// 检查是否超过限制
		if !m.rateLimitService.CheckLimit(c.Request.Context(), rateLimitKey) {
			// 超过限制，返回429状态码
			c.Header("Retry-After", "60") // 建议客户端60秒后重试
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "请求过于频繁，请稍后再试",
				"code":  "RATE_LIMIT_EXCEEDED",
			})
			c.Abort()
			return
		}
		
		// 继续处理请求
		c.Next()
	}
}

// getRateLimitKey 根据请求获取限流键
func (m *RateLimitMiddleware) getRateLimitKey(c *gin.Context) string {
	// 获取IP地址
	ip := c.ClientIP()
	
	// 获取路径
	path := c.Request.URL.Path
	
	// 根据路径确定限流策略
	limitType := m.getLimitTypeByPath(path)
	
	// 组合限流键：IP + 限制类型
	return ip + ":" + limitType
}

// getLimitTypeByPath 根据路径确定限流类型
func (m *RateLimitMiddleware) getLimitTypeByPath(path string) string {
	// 认证相关接口
	authPaths := []string{
		"/api/auth/login",
		"/api/auth/register",
		"/api/auth/refresh",
		"/api/auth/logout",
	}
	for _, authPath := range authPaths {
		if strings.HasPrefix(path, authPath) {
			return "auth"
		}
	}
	
	// 管理员接口
	if strings.HasPrefix(path, "/api/admin") {
		return "admin"
	}
	
	// 资源密集型接口
	resourceHeavyPaths := []string{
		"/api/query",
		"/api/charts/execute",
		"/api/dashboards/execute",
	}
	for _, heavyPath := range resourceHeavyPaths {
		if strings.HasPrefix(path, heavyPath) {
			return "resource_heavy"
		}
	}
	
	// 默认限制
	return "default"
}

// RateLimitByUser 根据用户ID进行限流
func (m *RateLimitMiddleware) RateLimitByUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 假设用户ID存储在上下文中的"userID"键中
		userID, exists := c.Get("userID")
		if !exists {
			// 未认证用户使用IP限流
			m.RateLimit()(c)
			return
		}
		
		// 获取路径
		path := c.Request.URL.Path
		
		// 根据路径确定限流策略
		limitType := m.getLimitTypeByPath(path)
		
		// 组合限流键：用户ID + 限制类型
		rateLimitKey := "user:" + userID.(string) + ":" + limitType
		
		// 检查是否超过限制
		if !m.rateLimitService.CheckLimit(c.Request.Context(), rateLimitKey) {
			// 超过限制，返回429状态码
			c.Header("Retry-After", "60") // 建议客户端60秒后重试
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "请求过于频繁，请稍后再试",
				"code":  "RATE_LIMIT_EXCEEDED",
			})
			c.Abort()
			return
		}
		
		// 继续处理请求
		c.Next()
	}
}
