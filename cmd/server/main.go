package main

import (
	"github.com/gin-gonic/gin"
	"github.com/iShinzoo/ai-rag/internal/database"
	"github.com/iShinzoo/ai-rag/pkg/config"
	"github.com/iShinzoo/ai-rag/pkg/logger"
)

func main() {
	cfg := config.LoadConfig()

	logger.InitLogger()

	database.ConnectDB(cfg)

	router := gin.Default()

	logger.Log.Info("server started on port " + cfg.Port)

	router.Run(":" + cfg.Port)
}
