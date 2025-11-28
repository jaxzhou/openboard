package service

import (
	"database/sql"
	"fmt"
	"openboard-backend/model"
)

// DatabaseInterface 数据库接口定义
type DatabaseInterface interface {
	// TestConnection 测试数据库连接
	TestConnection(req model.TestConnectionRequest) model.TestConnectionResponse
	
	// ScanMetadata 扫描数据库元数据
	ScanMetadata(ds model.DataSource) model.ScanMetadataResponse
	
	// GetConnectionString 获取数据库连接字符串
	GetConnectionString(ds model.DataSource) string
	
	// GetDriverName 获取数据库驱动名称
	GetDriverName() string
	
	// GetDefaultSchema 获取默认schema
	GetDefaultSchema() string
}

// DatabaseFactory 数据库工厂
type DatabaseFactory struct{}

// CreateDatabase 根据数据库类型创建对应的数据库实例
func (f *DatabaseFactory) CreateDatabase(dbType string) DatabaseInterface {
	switch dbType {
	case model.DataSourceMySQL:
		return &MySQLDatabase{}
	case model.DataSourcePostgreSQL:
		return &PostgreSQLDatabase{}
	case model.DataSourceSQLite:
		return &SQLiteDatabase{}
	case model.DataSourceSQLServer:
		return &SQLServerDatabase{}
	case model.DataSourceOracle:
		return &OracleDatabase{}
	case model.DataSourceMongoDB:
		return &MongoDBDatabase{}
	case model.DataSourceRedis:
		return &RedisDatabase{}
	default:
		return nil
	}
}

// BaseDatabase 基础数据库实现，提供通用功能
type BaseDatabase struct{}

// TestConnection 基础连接测试实现
func (b *BaseDatabase) TestConnection(req model.TestConnectionRequest) model.TestConnectionResponse {
	dsn := b.GetConnectionStringFromRequest(req)
	db, err := sql.Open(b.GetDriverName(), dsn)
	if err != nil {
		return model.TestConnectionResponse{
			Success: false,
			Message: fmt.Sprintf("连接失败: %v", err),
		}
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return model.TestConnectionResponse{
			Success: false,
			Message: fmt.Sprintf("Ping失败: %v", err),
		}
	}

	return model.TestConnectionResponse{
		Success: true,
		Message: "连接测试成功",
	}
}

// GetConnectionStringFromRequest 从请求中获取连接字符串
func (b *BaseDatabase) GetConnectionStringFromRequest(req model.TestConnectionRequest) string {
	// 这个方法应该被子类重写
	return ""
}

// ScanMetadata 基础元数据扫描实现
func (b *BaseDatabase) ScanMetadata(ds model.DataSource) model.ScanMetadataResponse {
	dsn := b.GetConnectionString(ds)
	db, err := sql.Open(b.GetDriverName(), dsn)
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("连接数据库失败: %v", err),
		}
	}
	defer db.Close()

	count, err := b.scanTablesAndViews(db, ds.ID, b.GetDefaultSchema())
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("扫描表信息失败: %v", err),
		}
	}

	return model.ScanMetadataResponse{
		Success: true,
		Message: "元数据扫描完成",
		Count:   count,
	}
}

// scanTablesAndViews 扫描表和视图信息（通用实现）
func (b *BaseDatabase) scanTablesAndViews(db *sql.DB, dataSourceID int64, schema string) (int, error) {
	// 这个方法应该被子类重写
	return 0, nil
}

// GetDriverName 获取驱动名称（需要子类实现）
func (b *BaseDatabase) GetDriverName() string {
	return ""
}

// GetDefaultSchema 获取默认schema（需要子类实现）
func (b *BaseDatabase) GetDefaultSchema() string {
	return ""
}

// GetConnectionString 获取连接字符串（需要子类实现）
func (b *BaseDatabase) GetConnectionString(ds model.DataSource) string {
	return ""
}