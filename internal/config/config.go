//go:build !test

package config

import (
	"context"
	"fmt"

	"3/internal/logger"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
)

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

type RedisCfg struct {
	Host     string `env:"REDIS_HOST"`
	Port     string `env:"REDIS_PORT" envDefault:"6379"`
	Password string `env:"REDIS_PASSWORD" envDefault:"password"`
}

type Config struct {
	Port     string `env:"PORT" envDefault:"8080"`
	Secret   string `env:"SECRET"`
	Postgres PostgresCfg
	Redis    RedisCfg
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
	if dbCfg.Password == "password" {
		logger.Custom.Info("no postgres password provided, consider using one != \"password\"")
	}
	cfg.Postgres = dbCfg

	var redisCfg RedisCfg
	if err := env.Parse(&redisCfg); err != nil {
		logger.Custom.Log(context.Background(), logger.LevelFatal, fmt.Sprintf("could not parse .env redis variables: %v", err))
	}
	if redisCfg.Host == "" {
		logger.Custom.Log(context.Background(), logger.LevelFatal, "no host for redis provided")
	}
	if redisCfg.Password == "password" {
		logger.Custom.Info("no redis password provided, consider using one != \"password\"")
	}
	cfg.Redis = redisCfg

	return cfg
}
