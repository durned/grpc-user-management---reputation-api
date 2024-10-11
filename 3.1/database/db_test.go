package database

import (
	"context"
	"fmt"
	"os"
	"testing"

	l "3.1/internal/logger"

	"github.com/jmoiron/sqlx"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

var db MyDB

// setup and teardown using testcontainers
func TestMain(m *testing.M) {
	ctx := context.Background()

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

	// get the container's host and port for connections
	host, _ := postgresContainer.Host(ctx)
	port, _ := postgresContainer.MappedPort(ctx, "5432")

	dsn := fmt.Sprintf("host=%s port=%s user=postgres dbname=test sslmode=disable", host, port.Port())

	db.db, err = sqlx.Connect("postgres", dsn)
	if err != nil {
		l.Custom.Log(ctx, l.LevelFatal, fmt.Sprintf("could not connect to PostgreSQL: %v", err))
	}

	// ping the db to verify it's ready
	err = db.db.Ping()
	if err != nil {
		l.Custom.Log(ctx, l.LevelFatal, fmt.Sprintf("could not ping PostgreSQL: %v", err))
	}

	// Run any necessary migrations
	_, errMigrate := db.db.Exec(migrateUser)
	if errMigrate != nil {
		l.Custom.Log(ctx, l.LevelFatal, fmt.Sprintf("could not create a crucial table: %v", errMigrate))
	}

	// run the tests
	code := m.Run()

	// cleanup: terminate the container
	db.db.Close()
	_ = postgresContainer.Terminate(ctx)

	// exit with the test status
	os.Exit(code)
}
