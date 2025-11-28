package model

import (
	"time"
)

// Dashboard 数据表盘模型
type Dashboard struct {
	ID           uint64                 `json:"id" gorm:"primaryKey"`
	Name         string                 `json:"name" gorm:"size:100;not null" binding:"required"`
	Description  string                 `json:"description" gorm:"type:text"`
	LayoutConfig map[string]interface{} `json:"layout_config" gorm:"type:json"`
	IsPublic     bool                   `json:"is_public" gorm:"default:false"`
	CreatedBy    uint64                 `json:"created_by" gorm:"not null"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	
	// 关联
	User     *User    `json:"user,omitempty" gorm:"foreignKey:CreatedBy"`
	Charts   []Chart  `json:"charts,omitempty" gorm:"foreignKey:DashboardID"`
}

// Chart 图表模型
type Chart struct {
	ID              uint64                 `json:"id" gorm:"primaryKey"`
	DashboardID     uint64                 `json:"dashboard_id" gorm:"not null" binding:"required"`
	Title           string                 `json:"title" gorm:"size:100;not null" binding:"required"`
	Description     string                 `json:"description" gorm:"type:text"`
	ChartType       string                 `json:"chart_type" gorm:"size:50;not null" binding:"required"`
	QueryID         *uint64                `json:"query_id" gorm:"default:null"`
	QueryConfig     map[string]interface{} `json:"query_config" gorm:"type:json"`
	ChartConfig     map[string]interface{} `json:"chart_config" gorm:"type:json;not null" binding:"required"`
	PositionX       int                    `json:"position_x" gorm:"default:0"`
	PositionY       int                    `json:"position_y" gorm:"default:0"`
	Width           int                    `json:"width" gorm:"default:6"`
	Height          int                    `json:"height" gorm:"default:4"`
	RefreshInterval  int                    `json:"refresh_interval" gorm:"default:0"` // 秒，0表示不自动刷新
	CreatedBy       uint64                 `json:"created_by" gorm:"not null"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
	
	// 关联
	Dashboard *Dashboard `json:"dashboard,omitempty" gorm:"foreignKey:DashboardID"`
	Query     *Query     `json:"query,omitempty" gorm:"foreignKey:QueryID"`
	User      *User      `json:"user,omitempty" gorm:"foreignKey:CreatedBy"`
}

// ChartDataCache 图表数据缓存模型
type ChartDataCache struct {
	ID        uint64                 `json:"id" gorm:"primaryKey"`
	ChartID   uint64                 `json:"chart_id" gorm:"not null"`
	CacheKey  string                 `json:"cache_key" gorm:"size:255;not null"`
	Data      map[string]interface{} `json:"data" gorm:"type:json;not null"`
	ExpiresAt time.Time              `json:"expires_at" gorm:"not null"`
	CreatedAt time.Time              `json:"created_at"`
	
	// 关联
	Chart *Chart `json:"chart,omitempty" gorm:"foreignKey:ChartID"`
}

// ChartFavorite 图表收藏模型
type ChartFavorite struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	UserID    uint64    `json:"user_id" gorm:"not null"`
	ChartID   uint64    `json:"chart_id" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	
	// 关联
	User  *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Chart *Chart `json:"chart,omitempty" gorm:"foreignKey:ChartID"`
}

// DashboardShare 表盘分享模型
type DashboardShare struct {
	ID         uint64     `json:"id" gorm:"primaryKey"`
	DashboardID uint64    `json:"dashboard_id" gorm:"not null"`
	SharedBy   uint64     `json:"shared_by" gorm:"not null"`
	SharedWith *uint64    `json:"shared_with" gorm:"default:null"` // NULL表示公开分享
	Permission string     `json:"permission" gorm:"size:20;default:read"` // read, write
	ShareToken *string    `json:"share_token" gorm:"size:255;unique;default:null"`
	ExpiresAt *time.Time `json:"expires_at" gorm:"default:null"`
	CreatedAt time.Time  `json:"created_at"`
	
	// 关联
	Dashboard *Dashboard `json:"dashboard,omitempty" gorm:"foreignKey:DashboardID"`
	SharedByUser *User   `json:"shared_by_user,omitempty" gorm:"foreignKey:SharedBy"`
	SharedWithUser *User  `json:"shared_with_user,omitempty" gorm:"foreignKey:SharedWith"`
}

// TableName 设置表名
func (Dashboard) TableName() string {
	return "dashboards"
}

func (Chart) TableName() string {
	return "charts"
}

func (ChartDataCache) TableName() string {
	return "chart_data_cache"
}

func (ChartFavorite) TableName() string {
	return "chart_favorites"
}

func (DashboardShare) TableName() string {
	return "dashboard_shares"
}