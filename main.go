package main

import (
	"log"
	"zeko-teacher/internal/config"
	"zeko-teacher/internal/router"
	"zeko-teacher/pkg/database"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()

	// 初始化数据库
	db, err := database.InitDB(cfg)
	//if err := db.AutoMigrate(&models.Resource{}); err != nil {
	//	log.Fatal("Failed to migrate database:", err)
	//}
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 初始化路由
	r := router.Setup(db, cfg)

	log.Printf("服务器启动在端口 %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
