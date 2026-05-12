package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"gin-gorm-demo/config"
	"gin-gorm-demo/models"
	"gin-gorm-demo/pkg/database"
	"gin-gorm-demo/pkg/logger"
	"gin-gorm-demo/routes"
)

func main() {
	// 加载配置
	cfg := config.LoadConfigOrDefault()

	// 初始化日志
	if err := logger.InitLogger(
		cfg.Log.Level,
		cfg.Log.Filename,
		cfg.Log.MaxSize,
		cfg.Log.MaxAge,
		cfg.Log.MaxBackups,
		cfg.Log.Compress,
	); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	logger.Info("Starting application...")

	// 初始化数据库
	if err := database.InitDatabase(&cfg.Database); err != nil {
		logger.Fatal("Failed to initialize database")
	}
	defer database.Close()

	// 自动迁移数据库表
	if err := database.DB.AutoMigrate(
		&models.User{},
		&models.Address{},
		&models.Product{},
		&models.Order{},
		&models.OrderItem{},
		&models.Role{},
	); err != nil {
		logger.Fatal("Failed to migrate database")
	}
	logger.Info("Database migration completed")

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 创建Gin引擎
	r := gin.New()

	// 设置路由
	routes.SetupRoutes(r)

	// 启动服务器
	addr := ":" + cfg.Server.Port
	logger.Info("Server started on " + addr)
	if err := r.Run(addr); err != nil {
		logger.Fatal("Failed to start server")
	}
}
