//go:build !test

package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	"3/internal/handlers"
	"3/internal/jwt"
	"3/internal/logger"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type server struct {
	router *echo.Echo
}

func (srv *server) setRoutes(h *handlers.MyHandler) {
	basicAuth := middleware.BasicAuth(h.MyBasicAuth)

	userGroup := srv.router.Group("/users")
	userGroup.GET("/login", h.Login(), basicAuth)
	userGroup.POST("", h.CreateUser())
	userGroup.GET("", h.GetUsers())
	userGroup.GET("/:id", h.GetUserById())
	userGroup.PATCH("", h.UpdateUser(), jwt.MyMiddleware)
	userGroup.DELETE("", h.DeleteUser(), jwt.MyMiddleware)
	userGroup.PUT("/:id/vote", h.VoteUser(), jwt.MyMiddleware)
	userGroup.DELETE("/:id/vote", h.WithdrawVote(), jwt.MyMiddleware)
}

func Run(ctx context.Context, h *handlers.MyHandler, port string) {
	stopChan := make(chan struct{})
	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())
	e.Logger.SetOutput(os.Stderr)

	srv := &server{e}

	srv.setRoutes(h)

	logger.Custom.Info("starting server...")

	go func() {
		if err := srv.router.Start(":" + port); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Custom.Log(ctx, logger.LevelFatal, fmt.Sprintf("error starting server: %v", err))
		}
		close(stopChan)
	}()

	<-ctx.Done()

	// graceful shutdown
	logger.Custom.Info("shutting down server...")
	if err := srv.router.Shutdown(ctx); err != nil {
		logger.Custom.Error(fmt.Sprintf("server forced to shutdown: %v", err))
	}

	// wait for the server to fully shut down
	<-stopChan

}
