package database

import (
	"errors"
	"fmt"

	"3/internal/config"
	"3/internal/logger"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func Migrate(cfg *config.PostgresCfg, trusted bool) error {
	var connection string
	if trusted {
		connection = fmt.Sprintf(`postgres://%s@%s:%s/%s?sslmode=%s`, cfg.Username, cfg.Host, cfg.Port, cfg.Dbname, cfg.SSLMode)
	} else {
		connection = fmt.Sprintf(`postgres://%s:%s@%s:%s/%s?sslmode=%s`, cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Dbname, cfg.SSLMode)
	}

	m, errMigrate := migrate.New(cfg.MigrationPath, connection)
	if errMigrate != nil {
		logger.Custom.Error(fmt.Sprintf("error setting up migrations: %v", errMigrate))
		return errMigrate
	}

	if errMigrate = m.Up(); errMigrate != nil && !errors.Is(errMigrate, migrate.ErrNoChange) {
		logger.Custom.Error(fmt.Sprintf("error running migrations: %v", errMigrate))
		return errMigrate
	}

	logger.Custom.Info("all migrations were successfully executed")

	return nil
}
