package main

// @title           Go OJ API
// @version         1.0
// @description     Go OJ 后端 API

// @host      http://127.0.0.1:8101
// @BasePath  /api

import (
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"backend/server/config"
	"backend/server/db"
	"backend/server/routes"
	"backend/server/sandbox"

	_ "backend/docs"
)

func main() {
	cfg := config.Load()
	ensureDir(filepath.Dir(cfg.DBPath))

	database, err := db.InitSQLite(cfg.DBPath)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}

	judgeWorker := sandbox.NewJudgeWorker(database)
	judgeWorker.Start(4) 

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	router := routes.Register(database, cfg)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	go func() {
		if err := router.Run(":" + cfg.Port); err != nil {
			log.Fatalf("server failed: %v", err)
		}
	}()

	<-sigChan
	log.Println("Shutting down server...")
	judgeWorker.Stop()
	log.Println("Server stopped")
}

func ensureDir(dir string) {
	if dir == "." || dir == "" {
		return
	}
	_ = os.MkdirAll(dir, 0755)
}
