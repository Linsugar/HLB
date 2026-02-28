package main

import (
	"community-marketplace/internal/cache"
	"community-marketplace/internal/config"
	"community-marketplace/internal/database"
	"community-marketplace/internal/router"
	"community-marketplace/internal/services"
	"community-marketplace/internal/tasks"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	if err := config.LoadConfig("config/config.yaml"); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 设置Gin模式
	gin.SetMode(config.AppConfig.Server.Mode)

	// 初始化数据库
	if err := database.InitDB(&config.AppConfig.Database); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 自动迁移数据库表
	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 初始化Redis
	if err := cache.InitRedis(); err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer cache.Close()

	// 初始化COS
	if err := services.InitCOS(); err != nil {
		log.Fatalf("Failed to initialize COS: %v", err)
	}

	// 启动定时任务
	tasks.StartScheduler()

	// 设置路由
	r := router.SetupRouter()

	// 启动服务器
	addr := ":" + config.AppConfig.Server.Port
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
