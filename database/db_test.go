package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"

	"3/internal/config"
	l "3/internal/logger"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const firstEmail string = "new@business.nu"

var (
	testDB    MyDB
	firstUser = GetUser{1, "Valerijs", "Valerijs", "user", 0}
)

// setup and teardown using testcontainers
func TestMain(m *testing.M) {
	ctx := context.Background()
	testDB.ctx = ctx

	postgresContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "postgres:latest",
			ExposedPorts: []string{"5432/tcp"},
			Env: map[string]string{
				"POSTGRES_HOST_AUTH_METHOD": "trust",
				"POSTGRES_DB":               "test",
			},
			WaitingFor: wait.ForListeningPort("5432/tcp"),
		},
		Started: true,
	})
	if err != nil {
		l.Custom.Log(ctx, l.LevelFatal, fmt.Sprintf("could not start PostgreSQL container: %v", err))
	}

	redisContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "redis:latest",
			ExposedPorts: []string{"6379/tcp"},
			Env: map[string]string{
				"REDIS_PASSWORD":         "test",
				"REDIS_MAXMEMORY_POLICY": "volatile-lru",
			},
			WaitingFor: wait.ForListeningPort("6379/tcp"),
		},
		Started: true,
	})
	if err != nil {
		l.Custom.Log(ctx, l.LevelFatal, fmt.Sprintf("could not start Redis container: %v", err))
	}

	// get the container's host and port for connections
	host, _ := postgresContainer.Host(ctx)
	port, _ := postgresContainer.MappedPort(ctx, "5432")

	cfg := config.PostgresCfg{Host: host, Port: port.Port(), Username: "postgres", Dbname: "test", SSLMode: "disable", Timezone: "UTC", MigrationPath: "file:./migrations"}

	testDB.db, err = sqlx.Connect("postgres", fmt.Sprintf("host=%s user=%s dbname=%s port=%s sslmode=%s TimeZone=%s", cfg.Host, cfg.Username, cfg.Dbname, cfg.Port, cfg.SSLMode, cfg.Timezone))
	if err != nil {
		l.Custom.Log(ctx, l.LevelFatal, fmt.Sprintf("could not connect to PostgreSQL: %v", err))
	}

	// ping the testDB to verify it's ready
	if err = testDB.db.Ping(); err != nil {
		l.Custom.Log(ctx, l.LevelFatal, fmt.Sprintf("could not ping PostgreSQL: %v", err))
	}

	if err = Migrate(&cfg, true); err != nil {
		l.Custom.Log(ctx, l.LevelFatal, fmt.Sprintf("migrations failed: %v", err))
	}

	// get the container's host and port for connections
	host, _ = redisContainer.Host(ctx)
	port, _ = redisContainer.MappedPort(ctx, "6379")

	cfgRedis := config.RedisCfg{
		Host:     host,
		Port:     port.Port(),
		Password: "test",
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfgRedis.Host, cfgRedis.Port),
		Password: cfgRedis.Password,
		DB:       0,
	})

	if _, err = redisClient.Ping(ctx).Result(); err != nil {
		l.Custom.Log(ctx, l.LevelFatal, fmt.Sprintf("could not ping Redis: %v", err))
	}
	testDB.redis = redisClient

	// run the tests
	code := m.Run()

	// cleanup: terminate the container
	testDB.db.Close()
	_ = postgresContainer.Terminate(ctx)

	// exit with the test status
	os.Exit(code)
}

func makeAdmin(id uint) error {
	var res sql.Result
	tx, err := testDB.db.Beginx()
	if err != nil {
		l.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return err
	}

	defer func() {
		if err != nil {
			if err = tx.Rollback(); err != nil {
				l.Custom.Error(fmt.Sprintf("rolling back a transaction failed: %v", err))
			}
		}
	}()

	if res, err = testDB.db.Exec("UPDATE users SET role = 'admin' WHERE id = $1", id); err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("user not found")
	}

	if err = tx.Commit(); err != nil {
		l.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return err
	}

	return nil
}
