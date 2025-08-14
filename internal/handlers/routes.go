package handlers

import (
	"net/http"

	"github.com/GoodNewsRing/GoodNewsRingHttpPushGoat/internal/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(pusherService *services.PusherService) *gin.Engine {
	r := gin.Default()

	// 配置CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"*"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"*"}
	r.Use(cors.New(config))

	// 创建处理器
	metricHandler := NewMetricHandler(pusherService)

	// 静态文件服务
	r.Static("/static", "./static")
	r.StaticFile("/", "./static/index.html")
	r.StaticFile("/favicon.ico", "./static/favicon.ico")

	// API路由组
	api := r.Group("/api")
	{
		// 指标管理
		api.GET("/metrics", metricHandler.GetMetrics)
		api.POST("/metrics", metricHandler.CreateMetric)
		api.PUT("/metrics/:id", metricHandler.UpdateMetric)
		api.DELETE("/metrics/:id", metricHandler.DeleteMetric)

		// 推送控制
		api.POST("/start", metricHandler.StartPush)
		api.POST("/stop", metricHandler.StopPush)

		// 状态查询
		api.GET("/status", metricHandler.GetStatus)
		api.GET("/metrics/:id/status", metricHandler.GetMetricStatus)

		// 健康检查
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "ok",
				"service": "GoodNewsRingHttpPushGoat",
				"port":    62570,
			})
		})
	}

	return r
}
