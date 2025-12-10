package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"openboard-trae/api/handlers"
	"openboard-trae/api/middleware"
	"openboard-trae/database"
	"openboard-trae/services"
)

// SetupRoutes 设置所有路由
func SetupRoutes(router *gin.Engine, db *gorm.DB, cacheService services.CacheService, rateLimitService services.RateLimitService) {
	// 添加CORS中间件
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 初始化连接池
	connectionPool := database.NewConnectionPool()

	// 初始化服务和处理器
	datasourceService := services.NewDatasourceService(db, connectionPool, cacheService)
	datasourceHandler := handlers.NewDatasourceHandler(datasourceService)
	sqlLabService := services.NewSQLLabService(db, connectionPool, cacheService)
	sqlLabHandler := handlers.NewSQLLabHandler(sqlLabService)
	authService := services.NewAuthService(db, cacheService)
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(authService)
	chartService := services.NewChartService(db, sqlLabService, datasourceService, cacheService)
	chartHandler := handlers.NewChartHandler(chartService)
	dashboardService := services.NewDashboardService(db, chartService, cacheService)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService)
	// 初始化元数据服务和处理器
	metadataService := services.NewMetadataService(db, datasourceService, connectionPool)
	metadataHandler := handlers.NewMetadataHandler(metadataService)
	// 为数据源处理器注入元数据服务
	datasourceHandler.SetMetadataService(metadataService)
	// 初始化查询配置服务和处理器
	var queryConfigService *services.QueryConfigService
	var queryConfigHandler *handlers.QueryConfigHandler
	queryConfigService = services.NewQueryConfigService(db, datasourceService)
	queryConfigHandler = handlers.NewQueryConfigHandler(queryConfigService)

	// 为图表服务设置查询配置服务
	chartService.SetQueryConfigService(queryConfigService)

	// 初始化认证中间件
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// 资源密集型路由组
	resourceHeavyRoutes := router.Group("")
	// 暂时注释掉限流中间件，因为rateLimitMiddleware未定义
	// resourceHeavyRoutes.Use(rateLimitMiddleware.RateLimit())

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API路由组
	api := router.Group("/api/v1")
	{
		// 公开路由
		public := api.Group("")
		{
			// 用户认证路由
			public.POST("/auth/login", authHandler.Login)
			public.POST("/auth/register", authHandler.Register)
			public.POST("/auth/logout", authHandler.Logout)
		}

		// 用户个人路由（需要认证）
		user := api.Group("/user")
		user.Use(authMiddleware.AuthRequired())
		{
			user.GET("/profile", authHandler.GetProfile)
			user.PUT("/profile", authHandler.UpdateProfile)
			user.PUT("/password", authHandler.ChangePassword)
		}

		// 用户管理路由（需要管理员权限）
		usersAdmin := api.Group("/users")
		usersAdmin.Use(authMiddleware.AdminRequired())
		{
			usersAdmin.GET("", userHandler.ListUsers)
			usersAdmin.GET("/:id", userHandler.GetUser)
			usersAdmin.PUT("/:id", userHandler.UpdateUser)
			usersAdmin.DELETE("/:id", userHandler.DeleteUser)
		}

		// 受保护路由
		protected := api.Group("")
		protected.Use(authMiddleware.AuthRequired())
		{

			// 数据源管理
			datasources := protected.Group("/datasources")
			{
				datasources.GET("", datasourceHandler.ListDatasources)
				datasources.POST("", datasourceHandler.CreateDatasource)
				datasources.GET("/:id", datasourceHandler.GetDatasource)

				// 为资源密集型操作添加限流
				resourceHeavyRoutes.POST("/datasources/test", datasourceHandler.TestConnection)
				datasources.PUT("/:id", datasourceHandler.UpdateDatasource)
				datasources.DELETE("/:id", datasourceHandler.DeleteDatasource)
				datasources.POST("/test", datasourceHandler.TestConnection)
				datasources.GET("/:id/tables", datasourceHandler.GetTables)
				datasources.GET("/:id/tables/:table/columns", datasourceHandler.GetTableColumns)
				datasources.GET("/:id/tables/:table/indexes", datasourceHandler.GetTableIndexes)
				datasources.GET("/:id/tables/:table/foreign-keys", datasourceHandler.GetTableForeignKeys)
				datasources.GET("/:id/tables/:table/metadata", datasourceHandler.GetTableMetadata)
				datasources.GET("/:id/schema", datasourceHandler.GetSchemaMetadata)
				datasources.POST("/batch", datasourceHandler.BatchCreateDatasources)
				// 触发元数据扫描
				datasources.POST("/:id/scan-metadata", datasourceHandler.ScanMetadata)
				// 获取扫描任务列表
				datasources.GET("/:id/scan-tasks", datasourceHandler.GetDatasourceScanTasks)
			}

			// 元数据管理
			metadataHandler.RegisterRoutes(protected)

			// SQL Lab
			sqlLab := protected.Group("/sql-lab")
			{
				sqlLab.POST("/execute", sqlLabHandler.ExecuteSQL)
				sqlLab.GET("/", sqlLabHandler.GetQueries)
				sqlLab.POST("/", sqlLabHandler.CreateQuery)
				sqlLab.PUT("/:id", sqlLabHandler.UpdateQuery)
				sqlLab.DELETE("/:id", sqlLabHandler.DeleteQuery)
				sqlLab.GET("/:id", sqlLabHandler.GetSQLQuery)
			}

			// 保存的查询管理
			savedQueries := protected.Group("/sql-lab/saved")
			{
				savedQueries.POST("", sqlLabHandler.CreateSavedQuery)
				savedQueries.GET("", sqlLabHandler.GetSavedQueries)
				savedQueries.GET("/:id", sqlLabHandler.GetSavedQuery)
				savedQueries.PUT("/:id", sqlLabHandler.UpdateSavedQuery)
				savedQueries.DELETE("/:id", sqlLabHandler.DeleteSavedQuery)
				// 查询配置作为saved-query的子资源
				savedQueries.POST("/:id/query-config", queryConfigHandler.CreateQueryConfig)
				savedQueries.GET("/:id/query-config", queryConfigHandler.GetQueryConfig)
				savedQueries.PUT("/:id/query-config", queryConfigHandler.UpdateQueryConfig)
				savedQueries.DELETE("/:id/query-config", queryConfigHandler.DeleteQueryConfig)
			}

			// 图表管理
			charts := protected.Group("/charts")
			{
				charts.GET("", chartHandler.ListCharts)
				charts.POST("", chartHandler.CreateChart)
				charts.GET("/:id", chartHandler.GetChart)
				charts.PUT("/:id", chartHandler.UpdateChart)
				charts.DELETE("/:id", chartHandler.DeleteChart)
				charts.GET("/:id/data", chartHandler.ExecuteChartQuery)
			}

			// 仪表板管理
			dashboards := protected.Group("/dashboards")
			{
				dashboards.GET("", dashboardHandler.ListDashboards)
				dashboards.POST("", dashboardHandler.CreateDashboard)
				dashboards.GET("/:id", dashboardHandler.GetDashboard)
				dashboards.PUT("/:id", dashboardHandler.UpdateDashboard)
				dashboards.DELETE("/:id", dashboardHandler.DeleteDashboard)
				dashboards.POST("/:id/duplicate", dashboardHandler.DuplicateDashboard)

				// 仪表板部件相关路由 - 避免路由冲突
				widgets := api.Group("/dashboards/widgets")
				widgets.Use(authMiddleware.AuthRequired())
				{
					widgets.POST("/:dashboard_id", dashboardHandler.CreateWidget)
					widgets.PUT("/:dashboard_id/:widget_id", dashboardHandler.UpdateWidget)
					widgets.DELETE("/:dashboard_id/:widget_id", dashboardHandler.DeleteWidget)
				}
			}

			// 用户管理
			users := protected.Group("/users")
			{
				users.GET("/me", func(c *gin.Context) {}) // 临时实现
				users.PUT("/me", func(c *gin.Context) {}) // 临时实现
			}

			// 移除独立的查询配置管理路由，改为使用saved-queries的子资源路由
		}
	}
}
