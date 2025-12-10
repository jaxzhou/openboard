package services

import (
	"context"
	"sync"
	"time"
)

// RateLimitService 限流服务接口
type RateLimitService interface {
	// CheckLimit 检查是否超过限制，返回true表示允许访问，false表示超过限制
	CheckLimit(ctx context.Context, key string) bool
	// SetLimit 设置特定键的限制，limit表示时间窗口内的最大请求数，window表示时间窗口
	SetLimit(key string, limit int, window time.Duration)
}

// LocalRateLimitService 本地内存实现的限流服务
type LocalRateLimitService struct {
	// limits 存储每个键的限制配置
	limits map[string]*limitConfig
	// buckets 存储每个键的请求桶
	buckets map[string]*tokenBucket
	// mu 用于保护并发访问
	mu sync.RWMutex
}

// limitConfig 限制配置
type limitConfig struct {
	Limit  int           // 时间窗口内的最大请求数
	Window time.Duration // 时间窗口
}

// tokenBucket 令牌桶
type tokenBucket struct {
	LastRefill time.Time // 上次填充时间
	Tokens     int       // 当前令牌数
}

// NewLocalRateLimitService 创建本地限流服务实例
func NewLocalRateLimitService() *LocalRateLimitService {
	service := &LocalRateLimitService{
		limits:  make(map[string]*limitConfig),
		buckets: make(map[string]*tokenBucket),
	}
	
	// 设置默认限制
	service.SetLimit("default", 100, time.Minute)        // 默认每分钟100次请求
	service.SetLimit("auth", 60, time.Minute)           // 认证相关接口每分钟60次
	service.SetLimit("resource_heavy", 30, time.Minute) // 资源密集型接口每分钟30次
	service.SetLimit("admin", 200, time.Minute)         // 管理员接口每分钟200次
	
	return service
}

// SetLimit 设置特定键的限制
func (s *LocalRateLimitService) SetLimit(key string, limit int, window time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.limits[key] = &limitConfig{
		Limit:  limit,
		Window: window,
	}
	
	// 重置对应的令牌桶
	delete(s.buckets, key)
}

// CheckLimit 检查是否超过限制
func (s *LocalRateLimitService) CheckLimit(ctx context.Context, key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// 获取限制配置，如果不存在则使用默认配置
	config, exists := s.limits[key]
	if !exists {
		config, _ = s.limits["default"]
	}
	
	// 获取或创建令牌桶
	bucket, exists := s.buckets[key]
	if !exists {
		// 新创建的令牌桶满令牌
		bucket = &tokenBucket{
			LastRefill: time.Now(),
			Tokens:     config.Limit,
		}
		s.buckets[key] = bucket
	}
	
	// 计算需要补充的令牌数
	now := time.Now()
	elapsed := now.Sub(bucket.LastRefill)
	newTokens := int(elapsed.Seconds() * float64(config.Limit) / config.Window.Seconds())
	
	if newTokens > 0 {
		// 补充令牌
		bucket.Tokens = min(bucket.Tokens+newTokens, config.Limit)
		bucket.LastRefill = now
	}
	
	// 检查是否有可用令牌
	if bucket.Tokens > 0 {
		// 消耗一个令牌
		bucket.Tokens--
		return true
	}
	
	return false
}

// min 返回两个整数中的较小值
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
