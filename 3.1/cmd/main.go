package main

import (
	"bufio"
	"context"
	"fmt"
	"os"

	"3.1/database"
	"3.1/internal/config"
	"3.1/internal/handlers"
	"3.1/internal/logger"
	"3.1/internal/server"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	cfg := config.Load()

	db, err := database.Connect(&cfg.Postgres)
	if err != nil {
		logger.Custom.Log(ctx, logger.LevelFatal, fmt.Sprintf("couldn't connect to database: %v", err))
	}

	server.Run(ctx, handlers.NewMyHandler(db), cfg.Port)

	bufio.NewReader(os.Stdin).ReadBytes('\n')
	cancel()
}
