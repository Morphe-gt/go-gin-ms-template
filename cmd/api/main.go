package main

import (
	"os"

	"github.com/Morphe-gt/ms-name/internal/api/middleware"
	"github.com/Morphe-gt/ms-name/internal/config"
	"github.com/Morphe-gt/ms-name/internal/platform/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()

	log := logger.Init(cfg.Env)
	defer logger.Sync()

	log.Info("Starting service",
		zap.String("env", cfg.Env),
		zap.String("port", cfg.Port),
	)

	r := gin.New()
	r.Use(middleware.Logger(log))
	r.Use(gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		log.Info("health check")
		c.JSON(200, gin.H{"status": "ok"})
	})

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal("server failed", zap.Error(err))
		os.Exit(1)
	}
}
