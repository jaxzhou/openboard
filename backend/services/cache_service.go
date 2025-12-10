package services

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/patrickmn/go-cache"
)

// CacheService 缓存服务接口
type CacheService interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string, dest interface{}) (bool, error)
	Delete(ctx context.Context, key string) error
	Clear(ctx context.Context, pattern string) error
}

// LocalCacheService 本地缓存服务实现
type LocalCacheService struct {
	cache *cache.Cache
}

// NewLocalCacheService 创建新的本地缓存服务
func NewLocalCacheService(defaultExpiration, cleanupInterval time.Duration) *LocalCacheService {
	return &LocalCacheService{
		cache: cache.New(defaultExpiration, cleanupInterval),
	}
}

// Set 设置缓存
func (s *LocalCacheService) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	// 如果值已经是字符串，直接存储
	if strVal, ok := value.(string); ok {
		s.cache.Set(key, strVal, expiration)
		return nil
	}

	// 否则将值序列化为JSON字符串
	jsonData, err := json.Marshal(value)
	if err != nil {
		return err
	}

	s.cache.Set(key, string(jsonData), expiration)
	return nil
}

// Get 获取缓存
func (s *LocalCacheService) Get(ctx context.Context, key string, dest interface{}) (bool, error) {
	val, found := s.cache.Get(key)
	if !found {
		return false, nil
	}

	// 如果目标是字符串指针，直接赋值
	if strPtr, ok := dest.(*string); ok && val != nil {
		*strPtr = val.(string)
		return true, nil
	}

	// 否则进行JSON反序列化
	jsonStr := val.(string)
	err := json.Unmarshal([]byte(jsonStr), dest)
	if err != nil {
		return false, err
	}

	return true, nil
}

// Delete 删除缓存
func (s *LocalCacheService) Delete(ctx context.Context, key string) error {
	s.cache.Delete(key)
	return nil
}

// Clear 清除匹配模式的缓存
func (s *LocalCacheService) Clear(ctx context.Context, pattern string) error {
	// 简单实现，实际项目中可能需要更复杂的匹配逻辑
	// 这里可以使用正则表达式或其他方式进行模式匹配
	for key := range s.cache.Items() {
		// 简化的模式匹配，实际使用时可能需要更复杂的实现
		// 这里使用通配符*匹配
		if pattern == "*" || strings.HasPrefix(pattern, "*") && strings.HasSuffix(pattern, "*") || strings.HasPrefix(key, strings.TrimSuffix(pattern, "*")) {
			s.cache.Delete(key)
		}
	}
	return nil
}
