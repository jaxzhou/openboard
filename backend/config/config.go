package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// AppConfig 应用配置
var AppConfig = &Config{}

// Config 配置结构体
type Config struct {
	Env        string
	ServerPort string
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
}

// Init 初始化配置
func Init() {
	// 加载 .env 文件
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using environment variables or defaults")
	}

	AppConfig.Env = getEnv("APP_ENV", "development")
	AppConfig.ServerPort = getEnv("SERVER_PORT", ":8080")
	AppConfig.DBHost = getEnv("DB_HOST", "localhost")
	AppConfig.DBPort = getIntEnv("DB_PORT", 3306)
	AppConfig.DBUser = getEnv("DB_USER", "root")
	AppConfig.DBPassword = getEnv("DB_PASSWORD", "password")
	AppConfig.DBName = getEnv("DB_NAME", "openboard")
	AppConfig.JWTSecret = getEnv("JWT_SECRET", "your-secret-key-change-in-production")
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getIntEnv 获取整数环境变量
func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}