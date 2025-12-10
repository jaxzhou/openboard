package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"
	"openboard-trae/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthService 认证服务
type AuthService struct {
	db          *gorm.DB
	cacheService CacheService
}

// NewAuthService 创建认证服务实例
func NewAuthService(db *gorm.DB, cacheService CacheService) *AuthService {
	return &AuthService{db: db, cacheService: cacheService}
}

// HashPassword 对密码进行哈希处理
func (s *AuthService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPasswordHash 验证密码哈希
func (s *AuthService) CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateToken 生成认证令牌
func (s *AuthService) GenerateToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// Login 用户登录
func (s *AuthService) Login(username, password string) (*models.User, string, error) {
	var user models.User
	result := s.db.Where("username = ? OR email = ?", username, username).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, "", errors.New("用户名或密码错误")
		}
		return nil, "", result.Error
	}

	// 检查密码
	hashed, _ := s.HashPassword(password)
	fmt.Printf("Password: %s, Hash: %s = %s\n ", password, user.PasswordHash, hashed)
	if !s.CheckPasswordHash(password, user.PasswordHash) {
		return nil, "", errors.New("用户名或密码错误")
	}

	// 检查用户状态
	if user.Status != "active" {
		return nil, "", errors.New("账户已被禁用")
	}

	// 生成令牌
	token, err := s.GenerateToken()
	if err != nil {
		return nil, "", err
	}

	// 存储令牌，有效期7天
	authToken := models.AuthToken{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	if err := s.db.Create(&authToken).Error; err != nil {
		return nil, "", err
	}

	return &user, token, nil
}

// Register 用户注册
func (s *AuthService) Register(username, email, password string) (*models.User, error) {
	// 检查用户名是否已存在
	var count int64
	s.db.Model(&models.User{}).Where("username = ?", username).Count(&count)
	if count > 0 {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	s.db.Model(&models.User{}).Where("email = ?", email).Count(&count)
	if count > 0 {
		return nil, errors.New("邮箱已被注册")
	}

	// 哈希密码
	hashedPassword, err := s.HashPassword(password)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := models.User{
		Username:     username,
		Email:        email,
		PasswordHash: hashedPassword,
		Role:         "user", // 默认普通用户
		Status:       "active",
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// ValidateToken 验证令牌
func (s *AuthService) ValidateToken(token string) (*models.User, error) {
	// 尝试从缓存获取
	cacheKey := fmt.Sprintf("auth_token:%s", token)
	var cachedUser models.User
	found, err := s.cacheService.Get(context.Background(), cacheKey, &cachedUser)
	if err == nil && found {
		return &cachedUser, nil
	}

	// 缓存未命中，从数据库查询
	var authToken models.AuthToken
	result := s.db.Preload("User").Where("token = ?", token).First(&authToken)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("无效的令牌")
		}
		return nil, result.Error
	}

	// 检查令牌是否过期
	if authToken.IsExpired() {
		return nil, errors.New("令牌已过期")
	}

	// 存入缓存，有效期为剩余时间
	remainingTime := authToken.ExpiresAt.Sub(time.Now())
	if remainingTime > 0 {
		s.cacheService.Set(context.Background(), cacheKey, authToken.User, remainingTime)
	}

	return &authToken.User, nil
}

// Logout 用户登出
func (s *AuthService) Logout(token string) error {
	// 清除缓存
	cacheKey := fmt.Sprintf("auth_token:%s", token)
	s.cacheService.Delete(context.Background(), cacheKey)

	// 从数据库删除
	return s.db.Where("token = ?", token).Delete(&models.AuthToken{}).Error
}

// GetUserByID 根据ID获取用户
func (s *AuthService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	result := s.db.First(&user, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, result.Error
	}
	return &user, nil
}

// ChangePassword 修改用户密码
func (s *AuthService) ChangePassword(userID uint, oldPassword, newPassword string) error {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return err
	}

	// 验证旧密码
	if !s.CheckPasswordHash(oldPassword, user.PasswordHash) {
		return errors.New("旧密码错误")
	}

	// 哈希新密码
	hashedPassword, err := s.HashPassword(newPassword)
	if err != nil {
		return err
	}

	// 更新密码
	return s.db.Model(user).Update("password_hash", hashedPassword).Error
}

// UpdateUser 更新用户信息
func (s *AuthService) UpdateUser(id uint, updates map[string]interface{}) (*models.User, error) {
	user, err := s.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	if err := s.db.Model(user).Updates(updates).Error; err != nil {
		return nil, err
	}

	// 重新加载用户信息
	if err := s.db.First(user, id).Error; err != nil {
		return nil, err
	}

	return user, nil
}