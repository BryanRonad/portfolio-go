package migration

import (
	"fmt"
	"path/filepath"

	"portfolio/backend/internal/common/config"
	"portfolio/backend/internal/common/logger"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func buildMigrationSourceURL(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	absPath = filepath.ToSlash(absPath)
	return "file://" + absPath, nil
}

func Run(cfg *config.DatabaseConfig) error {
	sourceURL, err := buildMigrationSourceURL(cfg.MigrationPath)
	if err != nil {
		return err
	}

	dsn := fmt.Sprintf("mysql://%s:%s@tcp(%s:%d)/%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
	)

	m, err := migrate.New(sourceURL, dsn)
	if err != nil {
		return fmt.Errorf("migration init failed: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migration failed: %w", err)
	}

	version, dirty, err := m.Version()
	if err != nil && err != migrate.ErrNilVersion {
		return fmt.Errorf("migration version check failed: %w", err)
	}

	logger.Info("migrations completed", "version", version, "dirty", dirty)
	return nil
}

func Rollback(cfg *config.DatabaseConfig) error {
	sourceURL, err := buildMigrationSourceURL(cfg.MigrationPath)
	if err != nil {
		return err
	}

	dsn := fmt.Sprintf("mysql://%s:%s@tcp(%s:%d)/%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
	)

	m, err := migrate.New(sourceURL, dsn)
	if err != nil {
		return fmt.Errorf("migration init failed: %w", err)
	}
	defer m.Close()

	if err := m.Steps(-1); err != nil {
		return fmt.Errorf("rollback failed: %w", err)
	}

	version, dirty, err := m.Version()
	if err != nil && err != migrate.ErrNilVersion {
		return fmt.Errorf("migration version check failed: %w", err)
	}

	logger.Info("rollback completed", "version", version, "dirty", dirty)
	return nil
}
