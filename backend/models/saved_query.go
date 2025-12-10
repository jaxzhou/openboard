package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// QueryParams 表示查询参数结构
type QueryParams struct {
	QueryType      string                   `json:"query_type"`
	Table          string                   `json:"table"`
	SelectedFields []string                 `json:"selected_fields"`
	Filters        []map[string]interface{} `json:"filters"`
	Sorts          []map[string]interface{} `json:"sorts"`
	Aggregates     []map[string]interface{} `json:"aggregates"`
	GroupByFields  []string                 `json:"group_by_fields"`
	Limit          int                      `json:"limit"`
}

// CreateQueryConfigRequest 创建查询配置的请求结构
type CreateQueryConfigRequest struct {
	QueryParams QueryParams `json:"query_params" binding:"required"`
	IsFavorite  bool        `json:"is_favorite"`
}

// UpdateQueryConfigRequest 更新查询配置的请求结构
type UpdateQueryConfigRequest struct {
	QueryParams QueryParams `json:"query_params" binding:"required"`
	IsFavorite  bool        `json:"is_favorite"`
}

// QueryConfig 表示与saved_query关联的查询配置
type QueryConfig struct {
	ID             uint        `gorm:"primaryKey" json:"id"`
	SavedQueryID   uint        `gorm:"not null" json:"saved_query_id"`
	QueryParams    string      `gorm:"type:text" json:"-"`    // 存储结构化查询参数的JSON字符串，不直接序列化
	QueryParamsObj QueryParams `gorm:"-" json:"query_params"` // 用于JSON序列化的查询参数对象，不映射到数据库
	IsFavorite     bool        `gorm:"default:false" json:"is_favorite"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
	DeletedAt      *time.Time  `gorm:"index" json:"deleted_at,omitempty"`

	// 关联
	SavedQuery SavedQuery `gorm:"foreignKey:SavedQueryID" json:"-"`
}

// BeforeSave 保存前钩子，将QueryParamsObj转换为JSON字符串
func (qc *QueryConfig) BeforeSave(tx *gorm.DB) error {
	data, err := json.Marshal(qc.QueryParamsObj)
	if err != nil {
		return err
	}
	qc.QueryParams = string(data)
	return nil
}

// AfterFind 查询后钩子，将JSON字符串解析为QueryParamsObj
func (qc *QueryConfig) AfterFind(tx *gorm.DB) error {
	if qc.QueryParams != "" {
		var params QueryParams
		if err := json.Unmarshal([]byte(qc.QueryParams), &params); err != nil {
			return err
		}
		qc.QueryParamsObj = params
	}
	return nil
}

// SavedQuery 表示用户保存的查询定义
// 该模型用于存储用户通过查询构建器创建的结构化查询
// 不直接保存生成的SQL，而是保存结构化的查询参数

type SavedQuery struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	UserID       uint       `json:"user_id"`
	DataSourceID uint       `gorm:"column:datasource_id" json:"datasource_id"`
	Title        string     `binding:"required" json:"title"`
	Description  string     `json:"description"`
	IsFavorite   bool       `gorm:"default:false" json:"is_favorite"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName 指定表名
func (SavedQuery) TableName() string {
	return "saved_queries"
}
