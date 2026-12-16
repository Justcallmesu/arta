package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/charmbracelet/log"
	"justcallmesu.com/arta/internal/common/logger"
	"justcallmesu.com/arta/internal/config"
	"justcallmesu.com/arta/internal/database"
	"justcallmesu.com/arta/internal/database/seeds"
)

func main() {

	configData, configError := config.LoadConfig()

	if configError != nil {
		slog.Error("Error loading configuration", "error", configError)
		os.Exit(1)
	}

	slog.SetDefault(logger.New(configData.AppEnv))

	if configData.AdminPassword == "" && configData.AppEnv != "development" {
		slog.Error("SEED_ADMIN_PASSWORD is required except in development")
		os.Exit(1)
	}

	database, databaseError := database.InitConnection(configData.DatabaseConfig)

	if databaseError != nil {
		slog.Error("Error initializing database connection", "error", databaseError)
		os.Exit(1)
	}

	defer func() {

		sqlDB, sqlDbError := database.DB()

		if sqlDbError != nil {
			slog.Error("Error getting database instance", "error", sqlDbError)
			os.Exit(1)
		}

		sqlDbError = sqlDB.Close()

		if sqlDbError != nil {
			slog.Error("Error closing database connection", "error", sqlDbError)
			os.Exit(1)
		}

		slog.Info("Database connection closed successfully")
	}()

	seedLogger := log.NewWithOptions(os.Stderr, log.Options{
		ReportCaller:    false,
		ReportTimestamp: true,
		TimeFormat:      time.StampMilli,
	})

	if err := seeds.PermissionSeeder(database, seedLogger); err != nil {
		slog.Error("Error seeding permissions", "error", err)
		os.Exit(1)
	}

	if err := seeds.RoleSeeder(database, seedLogger); err != nil {
		slog.Error("Error seeding roles", "error", err)
		os.Exit(1)
	}

	if err := seeds.RolePermissionSeeder(database, seedLogger); err != nil {
		slog.Error("Error seeding role permissions", "error", err)
		os.Exit(1)
	}

	if err := seeds.UserSeeder(database, seedLogger, configData); err != nil {
		slog.Error("Error seeding users", "error", err)
		os.Exit(1)
	}

	if err := seeds.AccountsSeeder(database, seedLogger); err != nil {
		slog.Error("Error seeding accounts", "error", err)
		os.Exit(1)
	}
}
