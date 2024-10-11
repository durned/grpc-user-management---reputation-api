package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	db "3.1/database"
	"3.1/internal/logger"
	"3.1/internal/models"
	"3.1/internal/sanitize"

	"github.com/labstack/echo/v4"
)

type MyHandler struct {
	db db.MyDatabase
}

func NewMyHandler(db db.MyDatabase) *MyHandler {
	return &MyHandler{db}
}

func (h *MyHandler) CreateUser() echo.HandlerFunc {
	return func(c echo.Context) error {
		var req models.RegisterReq

		if err := c.Bind(&req); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid body format, refer to the API documentation")
		}

		if err := sanitize.ValidateRegisterReq(&req); err != nil {
			return err
		}

		var err error
		req.Password, err = sanitize.HashPassword(req.Password)
		if err != nil {
			return models.ErrBackend
		}

		var id *uint
		if id, err = h.db.CreateUser(req.Email, req.Password, req.FirstName, req.LastName); err != nil {
			return err
		}

		logger.Custom.Info(fmt.Sprintf("user created: email=%s, id=%d", req.Email, *id))
		return c.JSON(http.StatusCreated, map[string]interface{}{
			"id": *id,
		})
	}
}

func (h *MyHandler) GetUsers() echo.HandlerFunc {
	return func(c echo.Context) error {
		var err error
		var page int
		var limit int

		if !(len(c.QueryParam("page")) > 0) {
			page = 1
		} else {
			page, err = strconv.Atoi(c.QueryParam("page"))
			if err != nil {
				return echo.NewHTTPError(http.StatusBadRequest, "page param must be a uint")
			}

			if page < 1 {
				return echo.NewHTTPError(http.StatusBadRequest, "page param must be greater than zero")
			}
		}

		if !(len(c.QueryParam("limit")) > 0) {
			limit = 10
		} else {
			limit, err = strconv.Atoi(c.QueryParam("limit"))
			if err != nil {
				return echo.NewHTTPError(http.StatusBadRequest, "page param must be a uint")
			}

			if limit < 1 || limit > 50 {
				return echo.NewHTTPError(http.StatusBadRequest, "limit param must be [1;50]")
			}
		}

		offset := (page - 1) * limit

		res, err := h.db.GetUsers(limit, offset)
		if err != nil {
			return err
		}

		return c.JSON(http.StatusOK, res)
	}
}

func (h *MyHandler) GetUserById() echo.HandlerFunc {
	return func(c echo.Context) error {
		var haveId uint64
		var err error
		if !(len(c.Param("id")) > 0) {
			return echo.NewHTTPError(http.StatusBadRequest, "empty path field")
		}

		if haveId, err = strconv.ParseUint(c.Param("id"), 10, 64); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "id must be of type uint")
		}

		var res *db.GetUser
		if res, err = h.db.GetUserById(haveId); err != nil {
			return err
		}

		return c.JSON(http.StatusOK, res)
	}
}

func (h *MyHandler) UpdateUser() echo.HandlerFunc {
	return func(c echo.Context) error {
		var req models.UpdateReq
		if err := c.Bind(&req); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid body format, refer to the API documentation")
		}

		if err := sanitize.ValidateUpdateReq(&req); err != nil {
			return err
		}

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

		var err error

		var newPassHash string
		if req.Password != "" {
			newPassHash, err = sanitize.HashPassword(req.Password)
			if err != nil {
				return models.ErrBackend
			}
		}

		var changes string
		changes, err = h.db.UpdateUser(emailString, newPassHash, req.FirstName, req.LastName)

		if err != nil {
			return err
		}

		logger.Custom.Info(fmt.Sprintf("updated user %s", emailString))
		return c.JSON(http.StatusOK, map[string]interface{}{
			"message": changes,
		})
	}
}

func (h *MyHandler) DeleteUser() echo.HandlerFunc {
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

		if err := h.db.DeleteUser(emailString); err != nil {
			return err
		}

		logger.Custom.Info("account deleted: " + emailString)
		return c.NoContent(http.StatusOK)
	}
}
