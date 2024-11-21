package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	db "3/database"
	myjwt "3/internal/jwt"
	"3/internal/logger"
	"3/internal/models"
	"3/internal/sanitize"

	"github.com/golang-jwt/jwt/v5"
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
			return models.ErrInvalidBody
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
		return c.JSON(http.StatusCreated, echo.Map{
			"id": *id,
		})
	}
}

func (h *MyHandler) GetUsers() echo.HandlerFunc {
	return func(c echo.Context) error {
		var (
			err   error
			page  uint64
			limit uint64
		)

		if !(len(c.QueryParam("page")) > 0) {
			page = 1
		} else {
			page, err = strconv.ParseUint(c.QueryParam("page"), 10, 32)
			if err != nil {
				return echo.NewHTTPError(http.StatusBadRequest, "page param must be a uint")
			}

			if page < 1 {
				return echo.NewHTTPError(http.StatusBadRequest, "page param must be greater than zero")
			}
		}

		if !(len(c.QueryParam("limit")) > 0) {
			limit = models.GetUsersMaxLimit
		} else {
			limit, err = strconv.ParseUint(c.QueryParam("limit"), 10, 32)
			if err != nil {
				return echo.NewHTTPError(http.StatusBadRequest, "page param must be a uint")
			}

			if limit < 1 || limit > models.GetUsersMaxLimit {
				return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("limit param must be [1;%d]", models.GetUsersMaxLimit))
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
		var (
			haveId uint64
			err    error
		)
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
		var (
			req models.UpdateReq
			err error
		)
		if err = c.Bind(&req); err != nil {
			return models.ErrInvalidBody
		}

		if err = sanitize.ValidateUpdateReq(&req); err != nil {
			return err
		}

		token, ok := c.Get("user").(*jwt.Token)
		if !ok {
			return echo.NewHTTPError(http.StatusBadRequest, "jwt token missing or invalid")
		}
		claims, ok := token.Claims.(*myjwt.CustomClaims) // by default claims is of type `jwt.MapClaims`
		if !ok {
			logger.Custom.Error("failed jwt claim cast")
			return models.ErrBackend
		}

		var res string
		actorId, actorRole := claims.Id, claims.Role

		if req.Id == actorId {
			if len(req.Password) > 0 {
				req.Password, err = sanitize.HashPassword(req.Password)
			}

			if len(req.Role) > 0 {
				switch actorRole {
				case models.USER:
					if req.Role != models.USER {
						return models.ErrUnauthorized
					}
					req.Role = "" // to avoid vacuous db changes
				case models.MODER:
					if req.Role == models.ADMIN {
						return models.ErrUnauthorized
					} else if req.Role == models.MODER {
						req.Role = "" // to avoid vacuous db changes
					}
				}
			}

			res, err = h.db.UpdateUser(req.Id, req.Password, req.FirstName, req.LastName, req.Role)
			if err != nil {
				return err
			}

			logger.Custom.Info(fmt.Sprintf("updated user %d", req.Id))
			return c.JSON(http.StatusOK, map[string]interface{}{
				"changes": res,
			})
		}

		switch actorRole {
		case models.ADMIN:
			if len(req.Password) > 0 {
				return models.ErrUnauthorized
			}
			// names should be mutable, right?
		default:
			return models.ErrUnauthorized
		}

		// if some fields were left the same,
		// have to avoid excess db requests
		if req.Password == "" && req.FirstName == "" && req.LastName == "" && req.Role == "" {
			return c.NoContent(http.StatusNoContent)
		}

		res, err = h.db.UpdateUser(req.Id, req.Password, req.FirstName, req.LastName, req.Role)
		if err != nil {
			return err
		}

		logger.Custom.Info(fmt.Sprintf("updated user %d", req.Id))
		return c.JSON(http.StatusOK, map[string]interface{}{
			"changes": res,
		})
	}
}

func (h *MyHandler) DeleteUser() echo.HandlerFunc {
	return func(c echo.Context) error {
		var req models.DeleteReq
		if err := c.Bind(&req); err != nil {
			return models.ErrInvalidBody
		}

		if err := sanitize.Validate.Struct(req); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, err)
		}

		token, ok := c.Get("user").(*jwt.Token)
		if !ok {
			return echo.NewHTTPError(http.StatusBadRequest, "jwt token missing or invalid")
		}
		claims, ok := token.Claims.(*myjwt.CustomClaims) // by default claims is of type `jwt.MapClaims`
		if !ok {
			logger.Custom.Error("failed jwt claim cast")
			return models.ErrBackend
		}

		actorId, actorRole := claims.Id, claims.Role

		if actorId == req.Id {
			if err := h.db.DeleteUser(req.Id); err != nil {
				return err
			}
			return c.NoContent(http.StatusOK)
		}

		switch actorRole {
		case models.ADMIN:
			if err := h.db.DeleteUser(req.Id); err != nil {
				return err
			}
			return c.NoContent(http.StatusOK)
		}

		return models.ErrUnauthorized
	}
}

func (h *MyHandler) VoteUser() echo.HandlerFunc {
	return func(c echo.Context) error {
		// param
		var (
			userId uint64
			err    error
		)
		if !(len(c.Param("id")) > 0) {
			return echo.NewHTTPError(http.StatusBadRequest, "empty path field")
		}

		if userId, err = strconv.ParseUint(c.Param("id"), 10, 64); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "id must be of type uint")
		}

		// body
		var req models.VoteReq
		if err = c.Bind(&req); err != nil {
			return models.ErrInvalidBody
		}

		if err = sanitize.Validate.Struct(req); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, err)
		}

		token, ok := c.Get("user").(*jwt.Token)
		if !ok {
			return echo.NewHTTPError(http.StatusBadRequest, "jwt token missing or invalid")
		}
		claims, ok := token.Claims.(*myjwt.CustomClaims) // by default claims is of type `jwt.MapClaims`
		if !ok {
			logger.Custom.Error("failed jwt claim cast")
			return models.ErrBackend
		}

		if userId == uint64(claims.Id) {
			return echo.NewHTTPError(http.StatusForbidden, "you cannot vote for yourself")
		}

		if err = h.db.VoteUser(uint(userId), req.Vote, claims.Id); err != nil {
			return err
		}

		return c.NoContent(http.StatusAccepted)
	}
}

func (h *MyHandler) WithdrawVote() echo.HandlerFunc {
	return func(c echo.Context) error {
		var (
			userId uint64
			err    error
		)
		if !(len(c.Param("id")) > 0) {
			return echo.NewHTTPError(http.StatusBadRequest, "empty path field")
		}

		if userId, err = strconv.ParseUint(c.Param("id"), 10, 64); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "id must be of type uint")
		}

		token, ok := c.Get("user").(*jwt.Token)
		if !ok {
			return echo.NewHTTPError(http.StatusBadRequest, "jwt token missing or invalid")
		}
		claims, ok := token.Claims.(*myjwt.CustomClaims) // by default claims is of type `jwt.MapClaims`
		if !ok {
			logger.Custom.Error("failed jwt claim cast")
			return models.ErrBackend
		}

		if userId == uint64(claims.Id) {
			return echo.NewHTTPError(http.StatusForbidden, "you cannot withdraw votes for your profile")
		}

		if err = h.db.WithdrawVote(uint(userId), claims.Id); err != nil {
			return err
		}

		return c.NoContent(http.StatusOK)
	}
}
