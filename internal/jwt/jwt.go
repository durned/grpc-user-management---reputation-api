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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

func myJWTKeyFunc(token *jwt.Token) (interface{}, error) {
	var (
		method *jwt.SigningMethodHMAC
		ok     bool
	)
	if method, ok = token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, status.Error(codes.InvalidArgument, "token has a wrong signing method")
	}
	if method != jwt.SigningMethodHS256 {
		return nil, status.Error(codes.InvalidArgument, "token has a wrong signing method")
	}

	return jwtSecret, nil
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

func cast(in interface{}) (*CustomClaims, error) {
	var (
		claimMap jwt.MapClaims
		ok       bool
	)

	if claimMap, ok = in.(jwt.MapClaims); !ok {
		return nil, models.ErrGRPCBackend
	}

	customClaims := CustomClaims{}

	if id, ok := claimMap["id"].(float64); ok {
		customClaims.Id = uint(id)
	} else {
		return nil, status.Error(codes.InvalidArgument, "jwt does not originate from this service")
	}

	if role, ok := claimMap["role"].(string); ok {
		customClaims.Role = role
	} else {
		return nil, status.Error(codes.InvalidArgument, "jwt does not originate from this service")
	}

	if exp, ok := claimMap["exp"].(float64); ok {
		customClaims.RegisteredClaims.ExpiresAt = &jwt.NumericDate{Time: time.Unix(int64(exp), 0)}
	} else {
		return nil, status.Error(codes.InvalidArgument, "jwt does not have an expiration time")
	}

	return &customClaims, nil
}

func JWTgRPCParser(tokenString string) (*CustomClaims, error) {
	token, err := jwt.Parse(tokenString, myJWTKeyFunc)
	if err != nil {
		// myJWTKeyFunc failed, safe to pass the error
		if _, ok := status.FromError(err); ok {
			return nil, err
		}

		// some jwt error which is an unwrapped error
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	// token.Claims is a map for some reason
	claims, err := cast(token.Claims) // by default claims is of type `jwt.MapClaims`
	if err != nil {
		logger.Custom.Error("failed jwt claim cast")
		return nil, err
	}

	return claims, nil
}
