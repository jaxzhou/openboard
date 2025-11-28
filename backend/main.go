package main

import (
	"log"
	"net/http"
	"openboard-backend/config"
	"openboard-backend/controller"
	"openboard-backend/database"
	"openboard-backend/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化数据库连接
	db, err := database.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// 设置Gin模式
	if config.AppConfig.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由
	r := gin.Default()

	// 配置CORS
	r.Use(middleware.CORS())

	// 创建数据源控制器
	datasourceController := controller.NewDataSourceController()
	// 创建元数据控制器
	metadataController := controller.NewMetadataController()
	// 创建查询控制器
	queryController := controller.NewQueryController(db)
	// 创建仪表盘控制器
	dashboardController := controller.NewDashboardController()
	// 创建图表控制器
	chartController := controller.NewChartController(db)

	// 路由分组
	api := r.Group("/api")
	{
		// 认证相关路由
		auth := api.Group("/auth")
		{
			auth.POST("/register", controller.Register)
			auth.POST("/login", controller.Login)
		}

		// 需要认证的路由
		protected := api.Group("/user")
		protected.Use(middleware.JWTAuth())
		{
			protected.GET("/profile", controller.GetUserProfile)
		}

		// 数据源相关路由
		datasource := api.Group("/datasource")
		{
			// 公开路由
			datasource.GET("/types", datasourceController.GetSupportedTypes)

			// 需要认证的路由
			protectedDatasource := datasource.Group("")
			protectedDatasource.Use(middleware.JWTAuth())
			{
				protectedDatasource.POST("", datasourceController.CreateDataSource)
				protectedDatasource.GET("", datasourceController.GetDataSources)
				protectedDatasource.POST("/test-connection", datasourceController.TestConnection)
				protectedDatasource.GET("/:id", datasourceController.GetDataSource)
				protectedDatasource.PUT("/:id", datasourceController.UpdateDataSource)
				protectedDatasource.DELETE("/:id", datasourceController.DeleteDataSource)

			}
		}

		// 元数据相关路由
		metadata := api.Group("/metadata")
		{
			// 需要认证的路由
			protectedMetadata := metadata.Group("")
			protectedMetadata.Use(middleware.JWTAuth())
			{
				protectedMetadata.POST("/scan", metadataController.ScanMetadata)
				protectedMetadata.GET("", metadataController.GetMetadata)
				protectedMetadata.GET("/:id", metadataController.GetMetadataDetail)
				protectedMetadata.GET("/:id/columns", metadataController.GetMetadataColumns)
			}
		}

		// 查询相关路由
		query := api.Group("/query")
		{
			// 需要认证的路由
			protectedQuery := query.Group("")
			protectedQuery.Use(middleware.JWTAuth())
			{
				protectedQuery.POST("", queryController.CreateQuery)
				protectedQuery.PUT("/:id", queryController.UpdateQuery)
				protectedQuery.GET("", queryController.GetQueryList)
				protectedQuery.GET("/:id", queryController.GetQueryDetail)
				protectedQuery.DELETE("/:id", queryController.DeleteQuery)
				protectedQuery.POST("/execute", queryController.ExecuteQuery)
				protectedQuery.POST("/validate", queryController.ValidateQuery)
				protectedQuery.POST("/build-sql", queryController.BuildSQL)
			}
		}

		// 仪表盘相关路由
		dashboard := api.Group("/dashboard")
		{
			// 需要认证的路由
			protectedDashboard := dashboard.Group("")
			protectedDashboard.Use(middleware.JWTAuth())
			{
				// 仪表盘管理
				protectedDashboard.POST("", dashboardController.CreateDashboard)
				protectedDashboard.GET("", dashboardController.GetDashboardList)
				protectedDashboard.GET("/:id", dashboardController.GetDashboard)
				protectedDashboard.PUT("/:id", dashboardController.UpdateDashboard)
				protectedDashboard.DELETE("/:id", dashboardController.DeleteDashboard)

				// 图表管理
				protectedDashboard.POST("/:id/charts", dashboardController.CreateChart)
				protectedDashboard.GET("/:id/charts", dashboardController.GetDashboardCharts)
				protectedDashboard.GET("/charts/:id", dashboardController.GetChart)
				protectedDashboard.PUT("/charts/:id", dashboardController.UpdateChart)
				protectedDashboard.DELETE("/charts/:id", dashboardController.DeleteChart)
				protectedDashboard.POST("/charts/:id/execute", dashboardController.ExecuteChartQuery)
				protectedDashboard.POST("/charts/:id/preview", dashboardController.GetChartPreview)
				protectedDashboard.POST("/charts/:id/duplicate", dashboardController.DuplicateChart)
				protectedDashboard.POST("/charts/batch-update", dashboardController.BatchUpdateCharts)
			}
		}

		// 图表管理相关路由
		charts := api.Group("/charts")
		{
			// 需要认证的路由
			protectedCharts := charts.Group("")
			protectedCharts.Use(middleware.JWTAuth())
			{
				// 图表管理
				protectedCharts.POST("", chartController.CreateChart)
				protectedCharts.GET("", chartController.GetChartList)
				protectedCharts.GET("/:id", chartController.GetChart)
				protectedCharts.PUT("/:id", chartController.UpdateChart)
				protectedCharts.DELETE("/:id", chartController.DeleteChart)
				protectedCharts.POST("/:id/execute", chartController.ExecuteChart)
				protectedCharts.POST("/:id/duplicate", chartController.DuplicateChart)
				protectedCharts.POST("/:id/add-to-dashboard", chartController.AddToDashboard)

				// 图表模板
				protectedCharts.GET("/templates", chartController.GetTemplates)
				protectedCharts.POST("/templates/:id/create", chartController.CreateFromTemplate)
			}
		}
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Server is running",
		})
	})

	log.Printf("Server starting on %s", config.AppConfig.ServerPort)
	log.Fatal(r.Run(config.AppConfig.ServerPort))
}
