package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"openboard-trae/api/routes"
	"openboard-trae/database"
	"openboard-trae/middleware"
	"openboard-trae/services"
)

func main() {
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// 初始化数据库连接
	db, err := database.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 连接池将在routes.SetupRoutes中初始化

	// 设置Gin模式
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建Gin引擎
	router := gin.Default()

	// 配置CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化缓存服务
	cacheService := services.NewLocalCacheService(5*time.Minute, 10*time.Minute)
	
	// 初始化限流服务
	rateLimitService := services.NewLocalRateLimitService()
	
	// 创建错误处理中间件
	errorHandlerMiddleware := middleware.NewErrorHandlerMiddleware()
	
	// 添加请求ID中间件
	router.Use(middleware.RequestIDMiddleware())
	
	// 添加错误处理中间件
	router.Use(errorHandlerMiddleware.ErrorHandler())
	
	// 设置路由
	routes.SetupRoutes(router, db, cacheService, rateLimitService)

	// 获取端口
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	// 启动服务器
	log.Printf("Server starting on port %s", port)
	if err := router.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}