package main

// @title           Go OJ API
// @version         1.0
// @description     Go OJ 后端 API
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      http://127.0.0.1:8101
// @BasePath  /api

import (
	"log"
	"os"
	"path/filepath"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"backend/internal/config"
	"backend/internal/db"
	"backend/internal/routes"

	_ "backend/docs"
)

func main() {
	cfg := config.Load()
	ensureDir(filepath.Dir(cfg.DBPath))

	database, err := db.InitSQLite(cfg.DBPath)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}

	router := routes.Register(database, cfg)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func ensureDir(dir string) {
	if dir == "." || dir == "" {
		return
	}
	_ = os.MkdirAll(dir, 0o755)
}
