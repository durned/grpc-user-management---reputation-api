//go:build !test

package database

import (
	"fmt"

	"3.1/internal/config"
	"3.1/internal/logger"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func Connect(cfg *config.PostgresCfg) (*MyDB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s", cfg.Host, cfg.Username, cfg.Password, cfg.Dbname, cfg.Port, cfg.SSLMode, cfg.Timezone)
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("couldn't connect to database: %v", err))
		return &MyDB{}, err
	}

	// Run any necessary migrations
	_, errMigrate := db.Exec(migrateUser)
	if errMigrate != nil {
		logger.Custom.Error(fmt.Sprintf("couldn't try to execute users table creation: %v", errMigrate))
	}

	/*
		myDB.Tables, err = listTables(db)
		if err != nil {
			logger.Custom.Error(fmt.Sprintf("couldn't list user tables: %v", err))
			return &MyDB{db, nil}, err
		}
	*/

	return &MyDB{db}, nil
}
