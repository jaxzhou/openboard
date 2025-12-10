package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

// ChartType 图表类型
type ChartType string

// 支持的图表类型
const (
	ChartTypeBar     ChartType = "bar"
	ChartTypeLine    ChartType = "line"
	ChartTypePie     ChartType = "pie"
	ChartTypeTable   ChartType = "table"
	ChartTypeScatter ChartType = "scatter"
	ChartTypeHeatmap ChartType = "heatmap"
	ChartTypePivot   ChartType = "pivot"
	ChartTypeMap     ChartType = "map"
)

// ChartConfig 图表配置（JSON类型）
type ChartConfig map[string]interface{}

// Value 实现driver.Valuer接口
func (c ChartConfig) Value() (driver.Value, error) {
	return json.Marshal(c)
}

// Scan 实现sql.Scanner接口
func (c *ChartConfig) Scan(value interface{}) error {
	if value == nil {
		*c = make(ChartConfig)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("invalid chart config format")
	}
	return json.Unmarshal(bytes, c)
}

// Chart 图表模型
type Chart struct {
	ID          uint        `json:"id" gorm:"primaryKey"`
	Title       string      `json:"title" gorm:"size:255;not null"`
	Description string      `json:"description" gorm:"size:1000"`
	Type        ChartType   `json:"type" gorm:"size:50;not null"`
	QueryID     uint        `json:"query_id" gorm:"index;not null"`
	Config      ChartConfig `json:"config" gorm:"type:jsonb;not null"`
	CreatedBy   uint        `json:"created_by" gorm:"index;not null"`
	UpdatedBy   uint        `json:"updated_by" gorm:"index;not null"`
	IsPublic    bool        `json:"is_public" gorm:"default:false"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`

	// 关联
	Creator User `json:"-" gorm:"foreignKey:CreatedBy"`
	Updater User `json:"-" gorm:"foreignKey:UpdatedBy"`
}

// TableName 设置表名
func (Chart) TableName() string {
	return "charts"
}

// BeforeCreate 创建前的钩子
func (c *Chart) BeforeCreate(tx *gorm.DB) error {
	c.CreatedAt = time.Now()
	c.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate 更新前的钩子
func (c *Chart) BeforeUpdate(tx *gorm.DB) error {
	c.UpdatedAt = time.Now()
	return nil
}

// CreateChartRequest 创建图表请求
type CreateChartRequest struct {
	Title       string      `json:"title" binding:"required"`
	Description string      `json:"description"`
	Type        ChartType   `json:"type" binding:"required"`
	QueryID     uint        `json:"query_id" binding:"required"`
	Config      ChartConfig `json:"config" binding:"required"`
	IsPublic    bool        `json:"is_public"`
}

// UpdateChartRequest 更新图表请求
type UpdateChartRequest struct {
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Type        ChartType   `json:"type"`
	QueryID     uint        `json:"query_id"`
	Config      ChartConfig `json:"config"`
	IsPublic    bool        `json:"is_public"`
}
