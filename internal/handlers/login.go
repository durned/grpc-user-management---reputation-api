package handlers

import (
	"fmt"
	"net/http"

	"3/internal/jwt"
	"3/internal/logger"
	"3/internal/models"

	"github.com/labstack/echo/v4"
)

func (h *MyHandler) Login() echo.HandlerFunc {
	return func(c echo.Context) error {
		emailString, ok := c.Get("email").(string)
		if !ok {
			logger.Custom.Error("key \"email\" from context is of unexpected type")
			return models.ErrBackend
		} else {
			if emailString == "" {
				logger.Custom.Error("key \"email\" in context is empty")
				return models.ErrBackend
			}
		}

		id, role, err := h.db.IdRoleForEmail(emailString)
		if err != nil {
			return models.ErrBackend
		}

		var res string
		if res, err = jwt.GenerateJWT(id, role); err != nil {
			return err
		}

		logger.Custom.Info(fmt.Sprintf("generated a token for user %d", id))
		return c.JSON(http.StatusOK, map[string]interface{}{
			"token": res,
		})
	}
}
