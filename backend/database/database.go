package database

import (
	"database/sql"
	"fmt"
	"log"
	"openboard-backend/config"

	_ "github.com/go-sql-driver/mysql"
)

// DB 全局数据库实例
var DB *sql.DB

// InitDB 初始化数据库连接
func InitDB() (*sql.DB, error) {
	config.Init()
	
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.AppConfig.DBUser,
		config.AppConfig.DBPassword,
		config.AppConfig.DBHost,
		config.AppConfig.DBPort,
		config.AppConfig.DBName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	// 测试连接
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	log.Println("Successfully connected to database")
	DB = db
	return db, nil
}