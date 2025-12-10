package database

import (
	"database/sql"
	"fmt"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ConnectionPool 数据库连接池管理器
type ConnectionPool struct {
	connections map[string]*sql.DB
	mutex       sync.RWMutex
}

// NewConnectionPool 创建新的连接池管理器
func NewConnectionPool() *ConnectionPool {
	return &ConnectionPool{
		connections: make(map[string]*sql.DB),
	}
}

// GetConnection 获取数据库连接
func (cp *ConnectionPool) GetConnection(dsn string, driver string) (*sql.DB, error) {
	// 使用dsn作为连接标识
	key := fmt.Sprintf("%s:%s", driver, dsn)

	// 尝试从连接池中获取已存在的连接
	cp.mutex.RLock()
	db, exists := cp.connections[key]
	cp.mutex.RUnlock()

	if exists {
		// 验证连接是否有效
		if err := db.Ping(); err == nil {
			return db, nil
		}
		// 如果连接无效，关闭它
		_ = db.Close()
	}

	// 创建新的连接
	newDB, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 设置连接池参数
	newDB.SetMaxOpenConns(25)
	newDB.SetMaxIdleConns(5)
	newDB.SetConnMaxLifetime(5 * time.Minute)

	// 验证连接
	if err := newDB.Ping(); err != nil {
		_ = newDB.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// 保存到连接池
	cp.mutex.Lock()
	cp.connections[key] = newDB
	cp.mutex.Unlock()

	return newDB, nil
}

// GetGormDB 获取GORM DB实例
func (cp *ConnectionPool) GetGormDB(dsn string, driver string) (*gorm.DB, error) {
	// 目前只支持MySQL驱动
	if driver != "mysql" {
		return nil, fmt.Errorf("only mysql driver is supported: %s", driver)
	}

	// 创建MySQL Dialector
	dialector := mysql.Open(dsn)

	// 创建GORM实例
	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to create gorm instance: %w", err)
	}

	return gormDB, nil
}

// CloseConnection 关闭指定连接
func (cp *ConnectionPool) CloseConnection(dsn string, driver string) error {
	key := fmt.Sprintf("%s:%s", driver, dsn)

	cp.mutex.Lock()
	defer cp.mutex.Unlock()

	db, exists := cp.connections[key]
	if !exists {
		return nil
	}

	err := db.Close()
	if err == nil {
		delete(cp.connections, key)
	}

	return err
}

// CloseAll 关闭所有连接
func (cp *ConnectionPool) CloseAll() {
	cp.mutex.Lock()
	defer cp.mutex.Unlock()

	for _, db := range cp.connections {
		_ = db.Close()
	}

	cp.connections = make(map[string]*sql.DB)
}

// GenerateDSN 根据数据库类型生成DSN
func GenerateDSN(driver string, params map[string]interface{}) (string, error) {
	switch driver {
	case "mysql":
		return generateMySQLDSN(params)
	case "postgres":
		return generatePostgresDSN(params)
	case "sqlite3":
		return generateSQLiteDSN(params)
	default:
		return "", fmt.Errorf("unsupported database driver: %s", driver)
	}
}

// generateMySQLDSN 生成MySQL DSN
func generateMySQLDSN(params map[string]interface{}) (string, error) {
	user, ok := params["user"].(string)
	if !ok {
		user = "root"
	}

	password, _ := params["password"].(string)
	host, ok := params["host"].(string)
	if !ok {
		host = "localhost"
	}

	port, ok := params["port"].(int)
	if !ok {
		port = 3306
	}

	dbname, ok := params["dbname"].(string)
	if !ok {
		return "", fmt.Errorf("dbname is required for MySQL")
	}

	charset, ok := params["charset"].(string)
	if !ok {
		charset = "utf8mb4"
	}

	parseTime, ok := params["parseTime"].(bool)
	if !ok {
		parseTime = true
	}

	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%t&loc=Local",
		user, password, host, port, dbname, charset, parseTime), nil
}

// generatePostgresDSN 生成PostgreSQL DSN
func generatePostgresDSN(params map[string]interface{}) (string, error) {
	user, ok := params["user"].(string)
	if !ok {
		user = "postgres"
	}

	password, _ := params["password"].(string)
	host, ok := params["host"].(string)
	if !ok {
		host = "localhost"
	}

	port, ok := params["port"].(int)
	if !ok {
		port = 5432
	}

	dbname, ok := params["dbname"].(string)
	if !ok {
		return "", fmt.Errorf("dbname is required for PostgreSQL")
	}

	sslmode, ok := params["sslmode"].(string)
	if !ok {
		sslmode = "disable"
	}

	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode), nil
}

// generateSQLiteDSN 生成SQLite DSN
func generateSQLiteDSN(params map[string]interface{}) (string, error) {
	file, ok := params["file"].(string)
	if !ok {
		return "", fmt.Errorf("file path is required for SQLite")
	}

	return file, nil
}