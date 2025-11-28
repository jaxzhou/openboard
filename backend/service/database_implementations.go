package service

import (
	"database/sql"
	"fmt"
	"openboard-backend/model"
	"time"

	"github.com/go-redis/redis/v8"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/net/context"
)

// MySQLDatabase MySQL数据库实现
type MySQLDatabase struct {
	BaseDatabase
}

func (m *MySQLDatabase) GetDriverName() string {
	return "mysql"
}

func (m *MySQLDatabase) GetDefaultSchema() string {
	return ""
}

func (m *MySQLDatabase) GetConnectionString(ds model.DataSource) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		ds.Username, ds.Password, ds.Host, ds.Port, ds.DbName)
}

func (m *MySQLDatabase) GetConnectionStringFromRequest(req model.TestConnectionRequest) string {
	port := *req.Port
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		req.Username, req.Password, req.Host, port, req.DbName)
}

func (m *MySQLDatabase) TestConnection(req model.TestConnectionRequest) model.TestConnectionResponse {
	dsn := m.GetConnectionStringFromRequest(req)
	db, err := sql.Open("mysql", dsn)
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
		Message: "MySQL连接测试成功",
	}
}

func (m *MySQLDatabase) ScanMetadata(ds model.DataSource) model.ScanMetadataResponse {
	dsn := m.GetConnectionString(ds)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("连接数据库失败: %v", err),
		}
	}
	defer db.Close()

	// 使用MetadataService来扫描和保存元数据
	metadataService := &MetadataService{}
	count, err := metadataService.scanTablesAndViewsForMySQL(db, ds.ID, "")
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("扫描表信息失败: %v", err),
		}
	}

	return model.ScanMetadataResponse{
		Success: true,
		Message: "MySQL元数据扫描完成",
		Count:   count,
	}
}

func (m *MySQLDatabase) scanTablesAndViews(db *sql.DB, dataSourceID int64, schema string) (int, error) {
	// MySQL查询表和视图
	query := `
		SELECT TABLE_NAME, TABLE_TYPE 
		FROM information_schema.TABLES 
		WHERE TABLE_SCHEMA = DATABASE()
	`
	rows, err := db.Query(query)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var tableName, tableType string
		if err := rows.Scan(&tableName, &tableType); err != nil {
			continue
		}
		count++
	}
	return count, nil
}

// PostgreSQLDatabase PostgreSQL数据库实现
type PostgreSQLDatabase struct {
	BaseDatabase
}

func (p *PostgreSQLDatabase) GetDriverName() string {
	return "postgres"
}

func (p *PostgreSQLDatabase) GetDefaultSchema() string {
	return "public"
}

func (p *PostgreSQLDatabase) GetConnectionString(ds model.DataSource) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		ds.Host, ds.Port, ds.Username, ds.Password, ds.DbName)
}

func (p *PostgreSQLDatabase) GetConnectionStringFromRequest(req model.TestConnectionRequest) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		req.Host, req.Port, req.Username, req.Password, req.DbName)
}

func (p *PostgreSQLDatabase) TestConnection(req model.TestConnectionRequest) model.TestConnectionResponse {
	dsn := p.GetConnectionStringFromRequest(req)
	db, err := sql.Open("postgres", dsn)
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
		Message: "PostgreSQL连接测试成功",
	}
}

func (p *PostgreSQLDatabase) ScanMetadata(ds model.DataSource) model.ScanMetadataResponse {
	dsn := p.GetConnectionString(ds)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("连接数据库失败: %v", err),
		}
	}
	defer db.Close()

	// 使用MetadataService来扫描和保存元数据
	metadataService := &MetadataService{}
	count, err := metadataService.scanTablesAndViewsForPostgreSQL(db, ds.ID, p.GetDefaultSchema())
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("扫描表信息失败: %v", err),
		}
	}

	return model.ScanMetadataResponse{
		Success: true,
		Message: "PostgreSQL元数据扫描完成",
		Count:   count,
	}
}

func (p *PostgreSQLDatabase) scanTablesAndViews(db *sql.DB, dataSourceID int64, schema string) (int, error) {
	// PostgreSQL查询表和视图
	query := `
		SELECT table_name, table_type 
		FROM information_schema.tables 
		WHERE table_schema = $1
	`
	rows, err := db.Query(query, schema)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var tableName, tableType string
		if err := rows.Scan(&tableName, &tableType); err != nil {
			continue
		}
		count++
	}
	return count, nil
}

// SQLiteDatabase SQLite数据库实现
type SQLiteDatabase struct {
	BaseDatabase
}

func (s *SQLiteDatabase) GetDriverName() string {
	return "sqlite3"
}

func (s *SQLiteDatabase) GetDefaultSchema() string {
	return ""
}

func (s *SQLiteDatabase) GetConnectionString(ds model.DataSource) string {
	return ds.DbName
}

func (s *SQLiteDatabase) GetConnectionStringFromRequest(req model.TestConnectionRequest) string {
	return req.DbName
}

func (s *SQLiteDatabase) TestConnection(req model.TestConnectionRequest) model.TestConnectionResponse {
	dsn := s.GetConnectionStringFromRequest(req)
	db, err := sql.Open("sqlite3", dsn)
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
		Message: "SQLite连接测试成功",
	}
}

func (s *SQLiteDatabase) ScanMetadata(ds model.DataSource) model.ScanMetadataResponse {
	dsn := s.GetConnectionString(ds)
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("连接数据库失败: %v", err),
		}
	}
	defer db.Close()

	// 使用MetadataService来扫描和保存元数据
	metadataService := &MetadataService{}
	count, err := metadataService.scanTablesAndViewsForSQLite(db, ds.ID, s.GetDefaultSchema())
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("扫描表信息失败: %v", err),
		}
	}

	return model.ScanMetadataResponse{
		Success: true,
		Message: "SQLite元数据扫描完成",
		Count:   count,
	}
}

func (s *SQLiteDatabase) scanTablesAndViews(db *sql.DB, dataSourceID int64, schema string) (int, error) {
	// SQLite查询表和视图
	query := `
		SELECT name, type 
		FROM sqlite_master 
		WHERE type IN ('table', 'view') 
		AND name NOT LIKE 'sqlite_%'
	`
	rows, err := db.Query(query)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var tableName, tableType string
		if err := rows.Scan(&tableName, &tableType); err != nil {
			continue
		}
		count++
	}
	return count, nil
}

// SQLServerDatabase SQL Server数据库实现
type SQLServerDatabase struct {
	BaseDatabase
}

func (s *SQLServerDatabase) GetDriverName() string {
	return "sqlserver"
}

func (s *SQLServerDatabase) GetDefaultSchema() string {
	return "dbo"
}

func (s *SQLServerDatabase) GetConnectionString(ds model.DataSource) string {
	return fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s",
		ds.Host, ds.Port, ds.Username, ds.Password, ds.DbName)
}

func (s *SQLServerDatabase) GetConnectionStringFromRequest(req model.TestConnectionRequest) string {
	return fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s;database=%s",
		req.Host, req.Port, req.Username, req.Password, req.DbName)
}

func (s *SQLServerDatabase) TestConnection(req model.TestConnectionRequest) model.TestConnectionResponse {
	dsn := s.GetConnectionStringFromRequest(req)
	db, err := sql.Open("sqlserver", dsn)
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
		Message: "SQL Server连接测试成功",
	}
}

func (s *SQLServerDatabase) ScanMetadata(ds model.DataSource) model.ScanMetadataResponse {
	dsn := s.GetConnectionString(ds)
	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("连接数据库失败: %v", err),
		}
	}
	defer db.Close()

	// 使用MetadataService来扫描和保存元数据
	metadataService := &MetadataService{}
	count, err := metadataService.scanTablesAndViewsForSQLServer(db, ds.ID, s.GetDefaultSchema())
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("扫描表信息失败: %v", err),
		}
	}

	return model.ScanMetadataResponse{
		Success: true,
		Message: "SQL Server元数据扫描完成",
		Count:   count,
	}
}

func (s *SQLServerDatabase) scanTablesAndViews(db *sql.DB, dataSourceID int64, schema string) (int, error) {
	// SQL Server查询表和视图
	query := `
		SELECT TABLE_NAME, TABLE_TYPE 
		FROM INFORMATION_SCHEMA.TABLES 
		WHERE TABLE_TYPE IN ('BASE TABLE', 'VIEW')
	`
	rows, err := db.Query(query)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var tableName, tableType string
		if err := rows.Scan(&tableName, &tableType); err != nil {
			continue
		}
		count++
	}
	return count, nil
}

// OracleDatabase Oracle数据库实现
type OracleDatabase struct {
	BaseDatabase
}

func (o *OracleDatabase) GetDriverName() string {
	return "godror"
}

func (o *OracleDatabase) GetDefaultSchema() string {
	return ""
}

func (o *OracleDatabase) GetConnectionString(ds model.DataSource) string {
	return fmt.Sprintf(`user="%s" password="%s" connectString="%s:%d/%s"`,
		ds.Username, ds.Password, ds.Host, ds.Port, ds.DbName)
}

func (o *OracleDatabase) GetConnectionStringFromRequest(req model.TestConnectionRequest) string {
	return fmt.Sprintf(`user="%s" password="%s" connectString="%s:%d/%s"`,
		req.Username, req.Password, req.Host, req.Port, req.DbName)
}

func (o *OracleDatabase) TestConnection(req model.TestConnectionRequest) model.TestConnectionResponse {
	dsn := o.GetConnectionStringFromRequest(req)
	db, err := sql.Open("godror", dsn)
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
		Message: "Oracle连接测试成功",
	}
}

func (o *OracleDatabase) ScanMetadata(ds model.DataSource) model.ScanMetadataResponse {
	dsn := o.GetConnectionString(ds)
	db, err := sql.Open("godror", dsn)
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("连接数据库失败: %v", err),
		}
	}
	defer db.Close()

	// 使用MetadataService来扫描和保存元数据
	metadataService := &MetadataService{}
	count, err := metadataService.scanTablesAndViewsForOracle(db, ds.ID, o.GetDefaultSchema())
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("扫描表信息失败: %v", err),
		}
	}

	return model.ScanMetadataResponse{
		Success: true,
		Message: "Oracle元数据扫描完成",
		Count:   count,
	}
}

func (o *OracleDatabase) scanTablesAndViews(db *sql.DB, dataSourceID int64, schema string) (int, error) {
	// Oracle查询表和视图
	query := `
		SELECT TABLE_NAME, 'TABLE' as TABLE_TYPE 
		FROM USER_TABLES
		UNION ALL
		SELECT VIEW_NAME, 'VIEW' as TABLE_TYPE 
		FROM USER_VIEWS
	`
	rows, err := db.Query(query)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var tableName, tableType string
		if err := rows.Scan(&tableName, &tableType); err != nil {
			continue
		}
		count++
	}
	return count, nil
}

// MongoDBDatabase MongoDB数据库实现
type MongoDBDatabase struct {
	BaseDatabase
}

func (m *MongoDBDatabase) GetDriverName() string {
	return "mongodb"
}

func (m *MongoDBDatabase) GetDefaultSchema() string {
	return ""
}

func (m *MongoDBDatabase) GetConnectionString(ds model.DataSource) string {
	return fmt.Sprintf("mongodb://%s:%s@%s:%d/%s",
		ds.Username, ds.Password, ds.Host, ds.Port, ds.DbName)
}

func (m *MongoDBDatabase) GetConnectionStringFromRequest(req model.TestConnectionRequest) string {
	return fmt.Sprintf("mongodb://%s:%s@%s:%d/%s",
		req.Username, req.Password, req.Host, req.Port, req.DbName)
}

// MongoDB数据库需要重写TestConnection方法
func (m *MongoDBDatabase) TestConnection(req model.TestConnectionRequest) model.TestConnectionResponse {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	uri := m.GetConnectionStringFromRequest(req)
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return model.TestConnectionResponse{
			Success: false,
			Message: fmt.Sprintf("连接失败: %v", err),
		}
	}
	defer client.Disconnect(ctx)

	if err := client.Ping(ctx, nil); err != nil {
		return model.TestConnectionResponse{
			Success: false,
			Message: fmt.Sprintf("Ping失败: %v", err),
		}
	}

	return model.TestConnectionResponse{
		Success: true,
		Message: "MongoDB连接测试成功",
	}
}

func (m *MongoDBDatabase) ScanMetadata(ds model.DataSource) model.ScanMetadataResponse {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	uri := m.GetConnectionString(ds)
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("连接数据库失败: %v", err),
		}
	}
	defer client.Disconnect(ctx)

	// 使用MetadataService来扫描和保存元数据
	metadataService := &MetadataService{}
	count, err := metadataService.scanMongoDBMetadata(ctx, client, ds.ID)
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("扫描MongoDB元数据失败: %v", err),
		}
	}

	return model.ScanMetadataResponse{
		Success: true,
		Message: "MongoDB元数据扫描完成",
		Count:   count,
	}
}

// RedisDatabase Redis数据库实现
type RedisDatabase struct {
	BaseDatabase
}

func (r *RedisDatabase) GetDriverName() string {
	return "redis"
}

func (r *RedisDatabase) GetDefaultSchema() string {
	return ""
}

func (r *RedisDatabase) GetConnectionString(ds model.DataSource) string {
	return fmt.Sprintf("%s:%d", ds.Host, ds.Port)
}

func (r *RedisDatabase) GetConnectionStringFromRequest(req model.TestConnectionRequest) string {
	return fmt.Sprintf("%s:%d", req.Host, req.Port)
}

// Redis数据库需要重写TestConnection方法
func (r *RedisDatabase) TestConnection(req model.TestConnectionRequest) model.TestConnectionResponse {
	ctx := context.Background()

	client := redis.NewClient(&redis.Options{
		Addr:     r.GetConnectionStringFromRequest(req),
		Password: req.Password,
		DB:       0, // 默认使用0号数据库
	})
	defer client.Close()

	if err := client.Ping(ctx).Err(); err != nil {
		return model.TestConnectionResponse{
			Success: false,
			Message: fmt.Sprintf("Ping失败: %v", err),
		}
	}

	return model.TestConnectionResponse{
		Success: true,
		Message: "Redis连接测试成功",
	}
}

func (r *RedisDatabase) ScanMetadata(ds model.DataSource) model.ScanMetadataResponse {
	ctx := context.Background()

	client := redis.NewClient(&redis.Options{
		Addr:     r.GetConnectionString(ds),
		Password: ds.Password,
		DB:       0,
	})
	defer client.Close()

	// 使用MetadataService来扫描和保存元数据
	metadataService := &MetadataService{}
	count, err := metadataService.scanRedisMetadata(ctx, client, ds.ID)
	if err != nil {
		return model.ScanMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("扫描Redis元数据失败: %v", err),
		}
	}

	return model.ScanMetadataResponse{
		Success: true,
		Message: "Redis元数据扫描完成",
		Count:   count,
	}
}
