//go:build !test

package database

import (
	"context"
	"fmt"

	"3/internal/config"
	"3/internal/logger"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

func Connect(ctx context.Context, cfg *config.PostgresCfg, redisCfg *config.RedisCfg) (*MyDB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s", cfg.Host, cfg.Username, cfg.Password, cfg.Dbname, cfg.Port, cfg.SSLMode, cfg.Timezone)
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("couldn't connect to database: %v", err))
		return nil, err
	}

	if err = db.Ping(); err != nil {
		logger.Custom.Error(fmt.Sprintf("could not ping PostgreSQL: %v", err))
		return nil, err
	}

	logger.Custom.Info("connected to Postgres")

	if err = Migrate(cfg, false); err != nil {
		return nil, err
	}

	var redisClient *redis.Client

	if redisCfg.Host != "" {
		redisClient = redis.NewClient(&redis.Options{
			Addr:     fmt.Sprintf("%s:%s", redisCfg.Host, redisCfg.Port),
			Password: redisCfg.Password,
			DB:       0,
		})

		if _, err = redisClient.Ping(ctx).Result(); err != nil {
			logger.Custom.Error(fmt.Sprintf("could not ping Redis: %v", err))
			return nil, err
		}

		logger.Custom.Info("connected to redis")
	} else {
		logger.Custom.Info("redis will not be used")
	}

	/*
		myDB.Tables, err = listTables(db)
		if err != nil {
			logger.Custom.Error(fmt.Sprintf("couldn't list user tables: %v", err))
			return &MyDB{db, nil}, err
		}
	*/

	return &MyDB{ctx, db, redisClient}, nil
}
