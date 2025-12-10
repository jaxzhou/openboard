package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
	"gorm.io/gorm"
)

// Dashboard 仪表板模型
type Dashboard struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	Title       string     `json:"title" gorm:"size:255;not null"`
	Description string     `json:"description" gorm:"size:1000"`
	Layout      Layout     `json:"layout" gorm:"type:jsonb;not null"`
	Config      DashboardConfig `json:"config" gorm:"type:jsonb"`
	CreatedBy   uint       `json:"created_by" gorm:"index;not null"`
	UpdatedBy   uint       `json:"updated_by" gorm:"index;not null"`
	IsPublic    bool       `json:"is_public" gorm:"default:false"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"-" gorm:"index"`

	// 关联
	Creator     User       `json:"-" gorm:"foreignKey:CreatedBy"`
	Updater     User       `json:"-" gorm:"foreignKey:UpdatedBy"`
	Widgets     []Widget   `json:"widgets,omitempty" gorm:"foreignKey:DashboardID"`
}

// TableName 设置表名
func (Dashboard) TableName() string {
	return "dashboards"
}

// BeforeCreate 创建前的钩子
func (d *Dashboard) BeforeCreate(tx *gorm.DB) error {
	d.CreatedAt = time.Now()
	d.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate 更新前的钩子
func (d *Dashboard) BeforeUpdate(tx *gorm.DB) error {
	d.UpdatedAt = time.Now()
	return nil
}

// Layout 仪表板布局配置
type Layout map[string]interface{}

// Value 实现driver.Valuer接口
func (l Layout) Value() (driver.Value, error) {
	return json.Marshal(l)
}

// Scan 实现sql.Scanner接口
func (l *Layout) Scan(value interface{}) error {
	if value == nil {
		*l = make(Layout)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("invalid layout format")
	}
	return json.Unmarshal(bytes, l)
}

// DashboardConfig 仪表板配置
type DashboardConfig map[string]interface{}

// Value 实现driver.Valuer接口
func (c DashboardConfig) Value() (driver.Value, error) {
	return json.Marshal(c)
}

// Scan 实现sql.Scanner接口
func (c *DashboardConfig) Scan(value interface{}) error {
	if value == nil {
		*c = make(DashboardConfig)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("invalid dashboard config format")
	}
	return json.Unmarshal(bytes, c)
}

// Widget 仪表板部件模型
type Widget struct {
	ID           uint         `json:"id" gorm:"primaryKey"`
	DashboardID  uint         `json:"dashboard_id" gorm:"index;not null"`
	ChartID      uint         `json:"chart_id" gorm:"index;not null"`
	Title        string       `json:"title" gorm:"size:255;not null"`
	Position     WidgetPosition `json:"position" gorm:"type:jsonb;not null"`
	Config       WidgetConfig `json:"config" gorm:"type:jsonb"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	DeletedAt    *time.Time   `json:"-" gorm:"index"`

	// 关联
	Dashboard    Dashboard    `json:"-" gorm:"foreignKey:DashboardID"`
	Chart        Chart        `json:"chart,omitempty" gorm:"foreignKey:ChartID"`
}

// TableName 设置表名
func (Widget) TableName() string {
	return "widgets"
}

// BeforeCreate 创建前的钩子
func (w *Widget) BeforeCreate(tx *gorm.DB) error {
	w.CreatedAt = time.Now()
	w.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate 更新前的钩子
func (w *Widget) BeforeUpdate(tx *gorm.DB) error {
	w.UpdatedAt = time.Now()
	return nil
}

// WidgetPosition 部件位置配置
type WidgetPosition struct {
	X      int `json:"x"`      // X坐标
	Y      int `json:"y"`      // Y坐标
	W      int `json:"w"`      // 宽度
	H      int `json:"h"`      // 高度
	MinW   int `json:"minW"`   // 最小宽度
	MinH   int `json:"minH"`   // 最小高度
	MaxW   int `json:"maxW"`   // 最大宽度
	MaxH   int `json:"maxH"`   // 最大高度
	I      string `json:"i"`   // 唯一标识符
	Moved  bool `json:"moved"` // 是否移动过
	Static bool `json:"static"` // 是否静态（不可移动）
}

// Value 实现driver.Valuer接口
func (p WidgetPosition) Value() (driver.Value, error) {
	return json.Marshal(p)
}

// Scan 实现sql.Scanner接口
func (p *WidgetPosition) Scan(value interface{}) error {
	if value == nil {
		*p = WidgetPosition{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("invalid widget position format")
	}
	return json.Unmarshal(bytes, p)
}

// WidgetConfig 部件配置
type WidgetConfig map[string]interface{}

// Value 实现driver.Valuer接口
func (c WidgetConfig) Value() (driver.Value, error) {
	return json.Marshal(c)
}

// Scan 实现sql.Scanner接口
func (c *WidgetConfig) Scan(value interface{}) error {
	if value == nil {
		*c = make(WidgetConfig)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("invalid widget config format")
	}
	return json.Unmarshal(bytes, c)
}

// CreateDashboardRequest 创建仪表板请求
type CreateDashboardRequest struct {
	Title       string          `json:"title" binding:"required"`
	Description string          `json:"description"`
	Layout      Layout          `json:"layout"`
	Config      DashboardConfig `json:"config"`
	IsPublic    bool            `json:"is_public"`
}

// UpdateDashboardRequest 更新仪表板请求
type UpdateDashboardRequest struct {
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Layout      Layout          `json:"layout"`
	Config      DashboardConfig `json:"config"`
	IsPublic    bool            `json:"is_public"`
}

// CreateWidgetRequest 创建部件请求
type CreateWidgetRequest struct {
	ChartID   uint          `json:"chart_id" binding:"required"`
	Title     string        `json:"title" binding:"required"`
	Position  WidgetPosition `json:"position" binding:"required"`
	Config    WidgetConfig  `json:"config"`
}

// UpdateWidgetRequest 更新部件请求
type UpdateWidgetRequest struct {
	Title     string        `json:"title"`
	Position  WidgetPosition `json:"position"`
	Config    WidgetConfig  `json:"config"`
}