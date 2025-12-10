package models

import (
	"time"

	"gorm.io/gorm"
)

// SQLQuery 表示SQL查询
type SQLQuery struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	UserID        uint           `json:"user_id"`
	DataSourceID  uint           `gorm:"column:datasource_id" json:"datasource_id"`
	Name          string         `json:"name" binding:"required"`  // 查询名称
	Query         string         `json:"query" binding:"required"` // SQL语句
	QueryParams   string         `json:"query_params"`             // 可视化查询参数的JSON表示
	ResultPreview string         `json:"result_preview"`
	Status        string         `json:"status"` // success, error, running
	Error         string         `json:"error"`
	Runtime       float64        `json:"runtime"` // 秒
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定表名
func (SQLQuery) TableName() string {
	return "sql_queries"
}
