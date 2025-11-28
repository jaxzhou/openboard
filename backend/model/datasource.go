package model

import (
	"time"
)

// DataSourceType 数据源类型
const (
	DataSourceMySQL      = "mysql"
	DataSourcePostgreSQL = "postgres"
	DataSourceSQLite     = "sqlite3"
	DataSourceSQLServer  = "sqlserver"
	DataSourceOracle     = "oracle"
	DataSourceMongoDB    = "mongodb"
	DataSourceRedis      = "redis"
)

// DataSource 数据源模型
type DataSource struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Host        string    `json:"host"`
	Port        int       `json:"port"`
	Username    string    `json:"username"`
	Password    string    `json:"-"`
	DbName      string    `json:"db_name"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedBy   int64     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateDataSourceRequest 创建数据源请求
type CreateDataSourceRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=50"`
	Type        string `json:"type" binding:"required,oneof=mysql postgres sqlite3 sqlserver oracle mongodb redis"`
	Host        string `json:"host" binding:"required"`
	Port        int    `json:"port" binding:"required,min=1,max=65535"`
	Username    string `json:"username" binding:"required"`
	Password    string `json:"password" binding:"required"`
	DbName      string `json:"dbName" binding:"required"`
	Description string `json:"description"`
}

// TestConnectionRequest 测试连接请求
type TestConnectionRequest struct {
	DataSourceID *int64 `json:"dataSourceId,omitempty"` // 可选，已保存的数据源ID
	Type         string `json:"type,omitempty"`         // 可选，数据库类型
	Host         string `json:"host,omitempty"`         // 可选，主机地址
	Port         *int   `json:"port,omitempty"`         // 可选，端口
	Username     string `json:"username,omitempty"`     // 可选，用户名
	Password     string `json:"password,omitempty"`     // 可选，密码
	DbName       string `json:"dbName,omitempty"`       // 可选，数据库名
}

// DataSourceResponse 数据源响应（不包含密码）
type DataSourceResponse struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Host        string    `json:"host"`
	Port        int       `json:"port"`
	Username    string    `json:"username"`
	DbName      string    `json:"db_name"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TestConnectionResponse 测试连接响应
type TestConnectionResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// DataSourceListResponse 数据源列表响应
type DataSourceListResponse struct {
	DataSources []DataSourceResponse `json:"data_sources"`
	Total       int                  `json:"total"`
}

// GetSupportedTypesResponse 获取支持的数据库类型响应
type GetSupportedTypesResponse struct {
	Types []DataSourceTypeInfo `json:"types"`
}

// DataSourceTypeInfo 数据库类型信息
type DataSourceTypeInfo struct {
	Type        string `json:"type"`
	Name        string `json:"name"`
	Description string `json:"description"`
	DefaultPort int    `json:"default_port"`
}

// GetSupportedTypes 获取支持的数据库类型
func GetSupportedTypes() []DataSourceTypeInfo {
	return []DataSourceTypeInfo{
		{
			Type:        DataSourceMySQL,
			Name:        "MySQL",
			Description: "MySQL 数据库",
			DefaultPort: 3306,
		},
		{
			Type:        DataSourcePostgreSQL,
			Name:        "PostgreSQL",
			Description: "PostgreSQL 数据库",
			DefaultPort: 5432,
		},
		{
			Type:        DataSourceSQLite,
			Name:        "SQLite",
			Description: "SQLite 数据库",
			DefaultPort: 0,
		},
		{
			Type:        DataSourceSQLServer,
			Name:        "SQL Server",
			Description: "Microsoft SQL Server",
			DefaultPort: 1433,
		},
		{
			Type:        DataSourceOracle,
			Name:        "Oracle",
			Description: "Oracle 数据库",
			DefaultPort: 1521,
		},
		{
			Type:        DataSourceMongoDB,
			Name:        "MongoDB",
			Description: "MongoDB NoSQL 数据库",
			DefaultPort: 27017,
		},
		{
			Type:        DataSourceRedis,
			Name:        "Redis",
			Description: "Redis 内存数据库",
			DefaultPort: 6379,
		},
	}
}
