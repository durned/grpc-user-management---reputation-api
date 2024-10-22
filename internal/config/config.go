//go:build !test

package config

import (
	"context"
	"fmt"

	"3/internal/logger"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
)

type Config struct {
	Port     string `env:"PORT" envDefault:"8080"`
	Secret   string `env:"SECRET"`
	Postgres PostgresCfg
}

type PostgresCfg struct {
	Host          string `env:"POSTGRES_HOST"`
	Port          string `env:"POSTGRES_PORT" envDefault:"5432"`
	Username      string `env:"POSTGRES_USERNAME" envDefault:"postgres"`
	Password      string `env:"POSTGRES_PASSWORD" envDefault:"password"`
	Dbname        string `env:"POSTGRES_DBNAME"`
	SSLMode       string `env:"POSTGRES_SSLMODE" envDefault:"disable"`
	Timezone      string `env:"POSTGRES_TIMEZONE" envDefault:"UTC"`
	MigrationPath string `env:"MIGRATION_PATH" envDefault:"file:./database/migrations"`
}

func Load() *Config {
	if err := godotenv.Load("./configs/.env"); err != nil {
		logger.Custom.Log(context.Background(), logger.LevelFatal, fmt.Sprintf("could not load .env file: %v", err))
	}

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		logger.Custom.Log(context.Background(), logger.LevelFatal, fmt.Sprintf("could not parse .env variables: %v", err))
	}
	if cfg.Port == "" {
		logger.Custom.Info("no PORT env var provided, defaulting to 8080")
	}
	if cfg.Secret == "" {
		logger.Custom.Log(context.Background(), logger.LevelFatal, "no SECRET env var provided")
	}

	var dbCfg PostgresCfg
	if err := env.Parse(&dbCfg); err != nil {
		logger.Custom.Log(context.Background(), logger.LevelFatal, fmt.Sprintf("could not parse .env postgres variables: %v", err))
	}
	if dbCfg.Dbname == "" {
		logger.Custom.Log(context.Background(), logger.LevelFatal, "no database name provided")
	}
	cfg.Postgres = dbCfg

	return cfg
}
