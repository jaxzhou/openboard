package model

import (
	"time"
)

// QueryType 查询类型
const (
	QueryTypeSelect    = "select"
	QueryTypeAggregate = "aggregate"
)

// Query 查询模型
type Query struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	MetadataID  int64     `json:"metadata_id"`
	Config      string    `json:"config"` // JSON格式的查询配置
	SQL         string    `json:"sql"`
	CreatedBy   int64     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// QueryConfig 查询配置
type QueryConfig struct {
	Type           string           `json:"type"`
	SelectedFields []string         `json:"selectedFields"`
	Filters        []QueryFilter    `json:"filters"`
	Aggregate      AggregateConfig  `json:"aggregate"`
}

// QueryFilter 查询筛选条件
type QueryFilter struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

// AggregateConfig 聚合配置
type AggregateConfig struct {
	GroupBy   []string           `json:"groupBy"`
	Functions []AggregateFunction `json:"functions"`
}

// AggregateFunction 聚合函数
type AggregateFunction struct {
	Field    string `json:"field"`
	Function string `json:"function"`
	Alias    string `json:"alias"`
}

// CreateQueryRequest 创建查询请求
type CreateQueryRequest struct {
	Title       string      `json:"title" binding:"required,min=2,max=100"`
	Description string      `json:"description"`
	Type        string      `json:"type" binding:"required,oneof=select aggregate"`
	MetadataID  int64       `json:"metadata_id" binding:"required"`
	Config      QueryConfig `json:"config" binding:"required"`
}

// UpdateQueryRequest 更新查询请求
type UpdateQueryRequest struct {
	Title       string      `json:"title" binding:"required,min=2,max=100"`
	Description string      `json:"description"`
	Type        string      `json:"type" binding:"required,oneof=select aggregate"`
	MetadataID  int64       `json:"metadata_id" binding:"required"`
	Config      QueryConfig `json:"config" binding:"required"`
}

// ExecuteQueryRequest 执行查询请求
type ExecuteQueryRequest struct {
	Config     QueryConfig `json:"config" binding:"required"`
	MetadataID int64       `json:"metadata_id" binding:"required"`
	SQL        string      `json:"sql"` // 内部使用的SQL字段
}

// ValidateQueryRequest 验证查询请求
type ValidateQueryRequest struct {
	Config     QueryConfig `json:"config" binding:"required"`
	MetadataID int64       `json:"metadata_id" binding:"required"`
	SQL        string      `json:"sql"` // 内部使用的SQL字段
}

// QueryResult 查询结果
type QueryResult struct {
	Columns      []map[string]interface{} `json:"columns"`
	Data         []map[string]interface{} `json:"data"`
	Total        int64                    `json:"total"`
	ExecutionTime int64                    `json:"executionTime"` // 毫秒
}

// ValidateQueryResponse 验证查询响应
type ValidateQueryResponse struct {
	Valid     bool   `json:"valid"`
	Error     string `json:"error,omitempty"`
	GeneratedSQL string `json:"generatedSql"`
}

// QueryListRequest 查询列表请求
type QueryListRequest struct {
	Page       int    `form:"page,default=1"`
	PageSize   int    `form:"page_size,default=20"`
	MetadataID int64  `form:"metadata_id"`
	Type       string `form:"type"`
}

// QueryListResponse 查询列表响应
type QueryListResponse struct {
	Items []QueryWithMetadata `json:"items"`
	Total int64               `json:"total"`
}

// QueryWithMetadata 带元数据信息的查询
type QueryWithMetadata struct {
	Query
	MetadataName string `json:"metadata_name"`
}

// QueryExecutor 查询执行器接口
type QueryExecutor interface {
	// ExecuteQuery 执行查询
	ExecuteQuery(req ExecuteQueryRequest, metadata Metadata, dataSource DataSource) (*QueryResult, error)
	
	// ValidateQuery 验证查询
	ValidateQuery(req ValidateQueryRequest, metadata Metadata, dataSource DataSource) (*ValidateQueryResponse, error)
	
	// BuildSQL 构建SQL语句
	BuildSQL(config QueryConfig, metadata Metadata, dbType string) (string, error)
}