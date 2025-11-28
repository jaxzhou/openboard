package model

import (
	"time"
)

// MetadataType 元数据类型
const (
	MetadataTypeTable    = "table"
	MetadataTypeView     = "view"
	MetadataTypeIndex    = "index"
	MetadataTypeRelation = "relation"
)

// Metadata 元数据模型
type Metadata struct {
	ID           int64     `json:"id"`
	DataSourceID int64     `json:"data_source_id"`
	Type         string    `json:"type"`
	Name         string    `json:"name"`
	Schema       string    `json:"schema"`
	ParentID     *int64    `json:"parent_id,omitempty"`
	Properties   string    `json:"properties"` // JSON格式的额外属性
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ScanMetadataRequest 扫描元数据请求
type ScanMetadataRequest struct {
	DataSourceID int64 `json:"data_source_id" binding:"required"`
}

// ScanMetadataResponse 扫描元数据响应
type ScanMetadataResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}

// GetMetadataRequest 获取元数据请求
type GetMetadataRequest struct {
	DataSourceID int64  `form:"data_source_id"`
	Type         string `form:"type"`
	Schema       string `form:"schema"`
}

// MetadataListResponse 元数据列表响应
type MetadataListResponse struct {
	Metadata []Metadata `json:"metadata"`
	Total    int        `json:"total"`
}

// TableInfo 表信息
type TableInfo struct {
	Name        string      `json:"name"`
	Schema      string      `json:"schema"`
	Type        string      `json:"type"`
	Columns     []ColumnInfo `json:"columns"`
	RowCount    int64       `json:"row_count"`
	Description string      `json:"description"`
}

// ColumnInfo 列信息
type ColumnInfo struct {
	Name           string `json:"name"`
	DataType       string `json:"data_type"`
	DataLength     *int   `json:"data_length,omitempty"`
	DataPrecision  *int   `json:"data_precision,omitempty"`
	DataScale      *int   `json:"data_scale,omitempty"`
	IsNullable     bool   `json:"is_nullable"`
	IsPrimaryKey   bool   `json:"is_primary_key"`
	IsUnique       bool   `json:"is_unique"`
	IsAutoIncrement bool  `json:"is_auto_increment"`
	DefaultValue   string `json:"default_value"`
	Description    string `json:"description"`
	OrdinalPosition int   `json:"ordinal_position"`
}

// MetadataColumn 元数据列信息（数据库表结构）
type MetadataColumn struct {
	ID              int64     `json:"id"`
	TableID         int64     `json:"table_id"`
	DataSourceID    int64     `json:"data_source_id"`
	Name            string    `json:"name"`
	DataType        string    `json:"data_type"`
	DataLength      *int      `json:"data_length,omitempty"`
	DataPrecision   *int      `json:"data_precision,omitempty"`
	DataScale       *int      `json:"data_scale,omitempty"`
	IsNullable      bool      `json:"is_nullable"`
	IsPrimaryKey    bool      `json:"is_primary_key"`
	IsUnique        bool      `json:"is_unique"`
	IsAutoIncrement bool      `json:"is_auto_increment"`
	DefaultValue    string    `json:"default_value"`
	ColumnComment   string    `json:"column_comment"`
	OrdinalPosition int       `json:"ordinal_position"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// GetColumnsRequest 获取列信息请求
type GetColumnsRequest struct {
	TableID      int64  `form:"table_id"`
	DataSourceID int64  `form:"data_source_id"`
}

// ColumnListResponse 列信息列表响应
type ColumnListResponse struct {
	Columns []MetadataColumn `json:"columns"`
	Total   int              `json:"total"`
}

// TableProperties 表属性（保存在properties字段中）
type TableProperties struct {
	RowCount    int64       `json:"row_count"`
	ColumnCount int         `json:"column_count"`
	Columns     []ColumnInfo `json:"columns"`
}

// DatabaseSchema 数据库模式信息
type DatabaseSchema struct {
	Tables []TableInfo `json:"tables"`
	Views  []TableInfo `json:"views"`
}