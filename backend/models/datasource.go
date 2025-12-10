package models

import (
	"time"

	"gorm.io/gorm"
)

// DataSource 数据源模型
type DataSource struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	Name          string         `json:"name" gorm:"size:255;not null;unique"`
	Type          string         `json:"type" gorm:"size:50;not null"` // mysql, postgres, sqlite, etc.
	Host          string         `json:"host" gorm:"size:255"`
	Port          string         `json:"port" gorm:"size:10"`
	Username      string         `json:"username" gorm:"size:255"`
	Password      string         `json:"password" gorm:"size:255"`
	Database      string         `json:"database" gorm:"size:255;column:database"`
	SslMode       string         `json:"ssl_mode" gorm:"size:50;default:'disable'"`
	ConnectionURL string         `json:"connection_url" gorm:"type:text"` // 保留字段，兼容老版本
	Description   string         `json:"description" gorm:"type:text"`
	IsActive      bool           `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
	CreatedBy     uint           `json:"created_by"`
}

// TableName 指定表名
func (DataSource) TableName() string {
	return "data_sources"
}

// DataSourceConnectionParams 数据源连接参数
type DataSourceConnectionParams struct {
	Host     string `json:"host" validate:"required"`
	Port     string `json:"port" validate:"required"`
	Username string `json:"username" validate:"required"`
	Password string `json:"password"`
	Database string `json:"database" validate:"required"`
}