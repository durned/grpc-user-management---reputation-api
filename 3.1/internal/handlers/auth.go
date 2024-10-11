package handlers

import (
	"net/http"

	"3.1/internal/sanitize"

	"github.com/labstack/echo/v4"
)

func (h *MyHandler) MyBasicAuth(login string, password string, c echo.Context) (bool, error) {
	if !(len(login) > 0) {
		return false, echo.NewHTTPError(http.StatusBadRequest, "email field is empty")
	} else if !(len(password) > 0) {
		return false, echo.NewHTTPError(http.StatusBadRequest, "password field is empty")
	}

	passwordHash, err := h.db.HashForEmail(login)
	if err != nil {
		return false, err
	}

	match := sanitize.CheckPasswordHash(password, passwordHash)
	if !match {
		// will send an unauthorized
		return false, nil
	}

	c.Set("email", login)
	return true, nil
}
