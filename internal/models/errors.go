package models

import (
	"errors"
	"net/http"

	"3/internal/logger"

	"github.com/labstack/echo/v4"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrBackend          = echo.NewHTTPError(http.StatusInternalServerError)
	ErrUnauthorized     = echo.NewHTTPError(http.StatusUnauthorized, "insufficient privileges")
	ErrInvalidBody      = echo.NewHTTPError(http.StatusBadRequest, "invalid body format, refer to the API documentation")
	ErrGRPCBackend      = status.Error(codes.Internal, "internal server error")
	ErrGRPCUnauthorized = status.Error(codes.PermissionDenied, "insufficient privileges")
)

func HTTPErrToGRPCErr(err error) error {
	var httpErr *echo.HTTPError
	if !errors.As(err, &httpErr) {
		logger.Custom.Error("error not of type *echo.HTTPError")
		return ErrGRPCBackend
	}

	msg, ok := httpErr.Message.(string)
	if !ok {
		logger.Custom.Error("field msg of echo.HTTPError is not a string")
		return ErrGRPCBackend
	}

	switch httpErr.Code {
	case http.StatusBadRequest:
		return status.Error(codes.InvalidArgument, msg)
	case http.StatusUnauthorized:
		return status.Error(codes.Unauthenticated, msg)
	case http.StatusForbidden:
		return status.Error(codes.PermissionDenied, msg)
	case http.StatusNotFound:
		return status.Error(codes.NotFound, msg)
	case http.StatusConflict:
		return status.Error(codes.AlreadyExists, msg)
	case http.StatusTooManyRequests:
		return status.Error(codes.ResourceExhausted, msg)
	case http.StatusInternalServerError:
		return status.Error(codes.Internal, msg)
	}

	// default: unexpected code, or not an error code
	logger.Custom.Error("unexpected/unknown error code")
	return ErrGRPCBackend
}
