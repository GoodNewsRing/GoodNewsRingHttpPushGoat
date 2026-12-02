// Command server 启动 HTTP 推送指标模拟器。
//
// 仓库里的 Dockerfile 编译的就是 cmd/server/main.go，而此前只有 internal 下的
// 库代码，没有 main，镜像构建必然失败。
package main

import (
	"log"

	"github.com/GoodNewsRing/GoodNewsRingHttpPushGoat/internal/config"
	"github.com/GoodNewsRing/GoodNewsRingHttpPushGoat/internal/handlers"
	"github.com/GoodNewsRing/GoodNewsRingHttpPushGoat/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadConfig()

	if config.AppConfig.LogLevel != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	pusherService := services.NewPusherService()
	router := handlers.SetupRoutes(pusherService)

	log.Printf("HTTP推送指标模拟器启动中，监听 %s", config.GetServerAddr())
	if err := router.Run(config.GetServerAddr()); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
