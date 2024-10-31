package sanitize

import (
	"errors"
	"net/http"
	"testing"

	"3/internal/models"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestValidateRegisterReq(t *testing.T) {
	var httpErr *echo.HTTPError
	a := assert.New(t)

	t.Run("Valid Request", func(t *testing.T) {
		validReq := &models.RegisterReq{
			Email:     "test@example.com",
			Password:  "ValidPass123!",
			FirstName: "John",
			LastName:  "Doe",
		}
		a.NoError(ValidateRegisterReq(validReq))
	})

	t.Run("Invalid Email", func(t *testing.T) {
		invalidEmailReq := &models.RegisterReq{
			Email:     "invalid-email",
			Password:  "ValidPass123!",
			FirstName: "John",
			LastName:  "Doe",
		}
		err := ValidateRegisterReq(invalidEmailReq)
		a.Error(err)
		a.True(errors.As(err, &httpErr))

		a.Equal(http.StatusBadRequest, httpErr.Code)
		a.Contains(httpErr.Message, "email: not a valid email address")
	})

	t.Run("Invalid Password", func(t *testing.T) {
		invalidPasswordReq := &models.RegisterReq{
			Email:     "test@example.com",
			Password:  "Password123",
			FirstName: "John",
			LastName:  "Doe",
		}
		err := ValidateRegisterReq(invalidPasswordReq)
		a.Error(err)
		a.True(errors.As(err, &httpErr))

		a.Equal(http.StatusBadRequest, httpErr.Code)
		a.Contains(httpErr.Message, "special character(s) required")
	})

	t.Run("Invalid First Name", func(t *testing.T) {
		invalidFirstNameReq := &models.RegisterReq{
			Email:     "test@example.com",
			Password:  "ValidPass123!",
			FirstName: "John123",
			LastName:  "Doe",
		}
		err := ValidateRegisterReq(invalidFirstNameReq)
		a.Error(err)
		a.True(errors.As(err, &httpErr))

		a.Equal(http.StatusBadRequest, httpErr.Code)
		a.Contains(httpErr.Message, "first_name: only alphabetic chars are allowed")
	})
}

func TestValidateUpdateReq(t *testing.T) {
	var httpErr *echo.HTTPError
	a := assert.New(t)

	t.Run("Valid Request", func(t *testing.T) {
		validReq := &models.UpdateReq{
			Id:        1,
			Password:  "ValidPass123!",
			FirstName: "John",
			LastName:  "Doe",
			Role:      models.USER,
		}
		a.NoError(ValidateUpdateReq(validReq))
	})

	t.Run("Empty Request", func(t *testing.T) {
		emptyReq := &models.UpdateReq{}
		err := ValidateUpdateReq(emptyReq)
		a.Error(err)
		a.True(errors.As(err, &httpErr))

		a.Equal(http.StatusBadRequest, httpErr.Code)
		a.Equal("all fields cannot be empty", httpErr.Message)
	})

	t.Run("Invalid Password", func(t *testing.T) {
		invalidPasswordReq := &models.UpdateReq{
			Id:        1,
			Password:  "pass",
			FirstName: "John",
			LastName:  "Doe",
			Role:      models.USER,
		}
		err := ValidateUpdateReq(invalidPasswordReq)
		a.Error(err)
		a.True(errors.As(err, &httpErr))

		a.Equal(http.StatusBadRequest, httpErr.Code)
		a.Contains(httpErr.Message, "password must be 8-32 chars long")
	})

	t.Run("Invalid Role", func(t *testing.T) {

		invalidRoleReq := &models.UpdateReq{
			Id:        1,
			FirstName: "John",
			LastName:  "Doe",
			Role:      "invalid_role",
		}
		err := ValidateUpdateReq(invalidRoleReq)
		a.Error(err)
		a.True(errors.As(err, &httpErr))

		a.Equal(http.StatusBadRequest, httpErr.Code)
		a.Equal("role: invalid role", httpErr.Message)
	})
}

func TestValidateRoles(t *testing.T) {
	a := assert.New(t)

	t.Run("Valid Roles", func(t *testing.T) {
		validRoles := []string{models.USER, models.MODER, models.ADMIN}
		for _, role := range validRoles {
			err := Validate.Var(role, "roles")
			a.NoError(err)
		}
	})

	t.Run("Invalid Role", func(t *testing.T) {
		invalidRole := "invalid_role"
		err := Validate.Var(invalidRole, "roles")
		a.Error(err)
	})
}

func TestValidatePassword(t *testing.T) {
	a := assert.New(t)

	t.Run("Valid Password", func(t *testing.T) {
		validPassword := "ValidPass123!"
		err := Validate.Var(validPassword, "my-passwords")
		a.NoError(err)
	})

	t.Run("Password Missing Special Character", func(t *testing.T) {
		missingSpecialChar := "ValidPass123"
		err := Validate.Var(missingSpecialChar, "my-passwords")
		a.Error(err)
	})

	t.Run("Password Too Short", func(t *testing.T) {
		tooShortPassword := "V1p!"
		err := Validate.Var(tooShortPassword, "my-passwords")
		a.Error(err)
	})
}

func TestRegExpFails(t *testing.T) {
	a := assert.New(t)
	t.Run("Valid Password", func(t *testing.T) {
		validPassword := "ValidPass123!"
		errorsSlice := RegExpFails(validPassword)
		a.Empty(errorsSlice)
	})

	t.Run("Missing Lowercase", func(t *testing.T) {
		missingLower := "VALIDPASS123!"
		errorsSlice := RegExpFails(missingLower)
		a.Contains(errorsSlice, "lowercase letter(s) required")
	})

	t.Run("Missing Uppercase", func(t *testing.T) {
		missingUpper := "validpass123!"
		errorsSlice := RegExpFails(missingUpper)
		a.Contains(errorsSlice, "uppercase letter(s) required")
	})

	t.Run("Missing Digit", func(t *testing.T) {
		missingDigit := "ValidPass!"
		errorsSlice := RegExpFails(missingDigit)
		a.Contains(errorsSlice, "digit(s) required")
	})

	t.Run("Special Characters Required", func(t *testing.T) {
		noSpecialChar := "ValidPass123"
		errorsSlice := RegExpFails(noSpecialChar)
		a.Contains(errorsSlice, "special character(s) required")
	})

	t.Run("Invalid Characters", func(t *testing.T) {
		invalidChar := "ValidPass123!ффф"
		errorsSlice := RegExpFails(invalidChar)
		a.Contains(errorsSlice, "password contains unallowed character(s)")
	})

	t.Run("Invalid length", func(t *testing.T) {
		tooShort := "V1p!"
		errorsSlice := RegExpFails(tooShort)
		a.Contains(errorsSlice, "password must be 8-32 chars long")
	})
}
