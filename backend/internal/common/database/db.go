package database

import (
	"database/sql"
	"fmt"
	"time"

	"portfolio/backend/internal/common/config"
	"portfolio/backend/internal/common/logger"

	_ "github.com/go-sql-driver/mysql"
)

func Connect(cfg *config.DatabaseConfig) (*sql.DB, error) {
	db, err := sql.Open("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("database open failed: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	logger.Info("database connected", "host", cfg.Host, "db", cfg.Name)
	return db, nil
}
