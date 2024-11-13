package main

import (
	"bufio"
	"context"
	"fmt"
	"os"

	"3/database"
	"3/internal/config"
	"3/internal/handlers"
	"3/internal/jwt"
	"3/internal/logger"
	"3/internal/server"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	cfg := config.Load(ctx)

	db, err := database.Connect(ctx, &cfg.Postgres, &cfg.Redis)
	if err != nil {
		logger.Custom.Log(ctx, logger.LevelFatal, fmt.Sprintf("couldn't set up a database connection(s): %v", err))
	}

	jwt.SetSecret(cfg.Secret)
	server.Run(ctx, handlers.NewMyHandler(db), cfg.Port)

	bufio.NewReader(os.Stdin).ReadBytes('\n')
	cancel()
}
