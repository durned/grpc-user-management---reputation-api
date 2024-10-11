package models

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// tags "required" and "email" are built-in.
// other checks are basically len() comparisons
// and switch statements on built-in regex

type RegisterReq struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,my-passwords"`
	FirstName string `json:"first_name" validate:"required,max=16,alpha"`
	LastName  string `json:"last_name" validate:"required,max=16,alpha"`
}

type UpdateReq struct {
	Password  string `json:"password" validate:"my-passwords"`
	FirstName string `json:"first_name" validate:"max=16,alpha"`
	LastName  string `json:"last_name" validate:"max=16,alpha"`
}

var (
	ErrBackend = echo.NewHTTPError(http.StatusInternalServerError)
)
