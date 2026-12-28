package main

import (
	"log/slog"
	"os"

	"hospital-management-api/config"
	"hospital-management-api/internal/app"
	"hospital-management-api/internal/database"
	"hospital-management-api/pkg/logger"
)

func main() {
	cfg := config.Load()
	log := logger.New()

	db, err := database.Connect(cfg, log)
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	if err := database.Migrate(db); err != nil {
		log.Error("failed to migrate database", "error", err)
		os.Exit(1)
	}

	seedAdmin(db, log)

	a := app.New(cfg, db, log)
	addr := ":" + cfg.AppPort
	log.Info("server starting", "addr", addr)
	if err := a.Echo.Start(addr); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func seedAdmin(db interface {
	Where(query interface{}, args ...interface{}) interface{}
}, log *slog.Logger) {
	// Placeholder replaced below with concrete *gorm.DB version.
}