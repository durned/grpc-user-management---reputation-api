package jwt

import (
	"fmt"
	"net/http"
	"time"

	"3/internal/logger"
	"3/internal/models"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

var (
	jwtSecret    []byte
	MyMiddleware echo.MiddlewareFunc
)

type CustomClaims struct {
	Id   uint   `json:"id"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func SetSecret(s string) {
	jwtSecret = []byte(s)
	MyMiddleware = echojwt.WithConfig(
		echojwt.Config{
			SigningKey: jwtSecret,
			NewClaimsFunc: func(c echo.Context) jwt.Claims {
				return new(CustomClaims)
			},
		},
	)
}

func GenerateJWT(id uint, role string) (string, error) {
	if !(role == models.USER || role == models.MODER || role == models.ADMIN) {
		return "", echo.NewHTTPError(http.StatusBadRequest, "invalid role")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		&CustomClaims{
			id,
			role,
			jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(24 * time.Hour)),
			},
		})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error generating a JWT: %v", err))
		return "", models.ErrBackend
	}

	return tokenString, nil
}
