//go:build !test

package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"

	"3/database"
	"3/internal/handlers"
	"3/internal/jwt"
	"3/internal/logger"
	"3/internal/service"

	"git.foxminded.ua/foxstudent107347/grpc-helper/myrpc"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"google.golang.org/grpc"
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

func Run(ctx context.Context, db *database.MyDB, httpPort string, grpcPort string) error {
	h := handlers.NewMyHandler(db)

	echoStopChan := make(chan struct{})
	grpcStopChan := make(chan struct{})

	// gRPC
	logger.Custom.Info("starting gRPC server...")
	listener, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("failed to listen on port %s: %v", grpcPort, err))
		return err
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(service.JWTAuthInterceptor),
	)
	myrpc.RegisterUserServiceServer(grpcServer, &service.UserService{DB: db})

	go func() {
		if err := grpcServer.Serve(listener); err != nil {
			logger.Custom.Log(ctx, logger.LevelFatal, fmt.Sprintf("gRPC server failed to serve: %v", err))
		}
		close(grpcStopChan)
	}()

	// echo
	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())
	e.Logger.SetOutput(os.Stderr)

	srv := &server{e}
	srv.setRoutes(h)

	logger.Custom.Info("starting HTTP server...")
	go func() {
		if err := srv.router.Start(":" + httpPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Custom.Log(ctx, logger.LevelFatal, fmt.Sprintf("error starting HTTP server: %v", err))
		}
		close(echoStopChan)
	}()

	<-ctx.Done()

	// graceful shutdown
	logger.Custom.Info("shutting down gRPC server...")
	grpcServer.GracefulStop()

	logger.Custom.Info("shutting down HTTP server...")
	if err = srv.router.Shutdown(ctx); err != nil {
		logger.Custom.Error(fmt.Sprintf("HTTP server forced to shutdown: %v", err))
	}

	// wait for the servers to fully shut down
	<-grpcStopChan
	<-echoStopChan

	return nil
}
