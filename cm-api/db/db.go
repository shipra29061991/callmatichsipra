package database

import (
	"cm-api/utils"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect() (*gorm.DB, error) {

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		utils.GetEnv("DB_HOST", "localhost"),
		utils.GetEnv("DB_PORT", "5432"),
		utils.GetEnv("DB_USER", "postgres"),
		utils.GetEnv("DB_PASSWORD", "postgres"),
		utils.GetEnv("DB_NAME", "appdb"),
		utils.GetEnv("DB_SSLMODE", "disable"),
		utils.GetEnv("DB_TIMEZONE", "UTC"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})

	if err != nil {
		utils.Logger.Info("failed to connect to db", "error", err)
		return nil, err

	}

	// SQLite best practices
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(5)
	sqlDB.SetMaxOpenConns(25)           // max open connections
	sqlDB.SetMaxIdleConns(10)           // max idle connections
	sqlDB.SetConnMaxLifetime(time.Hour) // max lifetime of a connection
	sqlDB.SetConnMaxIdleTime(30 * time.Minute)

	db.Exec("PRAGMA journal_mode = WAL;")
	db.Exec("PRAGMA foreign_keys = ON;")

	return db, nil
}
