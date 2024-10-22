package sanitize

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strings"

	"3/internal/logger"
	"3/internal/models"

	"github.com/dlclark/regexp2"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

var Validate *validator.Validate

func init() {
	Validate = validator.New()

	// https://github.com/go-playground/validator/blob/a947377040f8ebaee09f20d09a745ec369396793/_examples/struct-level/main.go#L68
	Validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// https://github.com/go-playground/validator/blob/a947377040f8ebaee09f20d09a745ec369396793/_examples/custom-validation/main.go#L20
	if err := Validate.RegisterValidation("my-passwords", ValidatePassword); err != nil {
		panic(err)
	}
	if err := Validate.RegisterValidation("roles", ValidateRoles); err != nil {
		panic(err)
	}
}

func ValidateRoles(fl validator.FieldLevel) bool {
	switch fl.Field().Kind() {
	case reflect.String:
		role := fl.Field().String()
		return role == models.USER || role == models.MODER || role == models.ADMIN
	default:
		logger.Custom.Error("unexpected field type")
	}

	return false
}

func ValidatePassword(fl validator.FieldLevel) bool {
	passwordRegex := fmt.Sprintf(`^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[%s])[A-Za-z\d%s]{8,32}$`, specialChars, specialChars)

	switch fl.Field().Kind() {
	case reflect.String:
		pass := fl.Field().String()
		ok, err := regexp2.MustCompile(passwordRegex, 0).MatchString(pass)
		if err != nil {
			logger.Custom.Error(fmt.Sprintf("error "))
			return false
		}
		return ok
	default:
		logger.Custom.Error("unexpected field type")
	}

	return false
}

func ValidateRegisterReq(req *models.RegisterReq) error {
	err := Validate.Struct(req)
	if err != nil {
		var invalidValidationError *validator.InvalidValidationError
		if errors.As(err, &invalidValidationError) {
			logger.Custom.Error(err.Error())
			return models.ErrBackend
		}

		var errString string
		for _, err := range err.(validator.ValidationErrors) {
			switch err.StructField() {
			case "Email":
				errString += "email: "
				switch err.Tag() {
				case "required":
					errString += requiredTagErrStr
				case "email":
					errString += "not a valid email address"
				}
			case "Password":
				errString += "password: "
				switch err.Tag() {
				case "required":
					errString += "required field; "
				case "my-passwords":
					var passConstraints []string
					temp := RegExpFails(req.Password)
					for i := range temp {
						passConstraints = append(passConstraints, temp[i]+"; ")
					}
					errString += strings.Join(passConstraints, ", ")
				}
			case "FirstName":
				errString += "first_name: "
				switch err.Tag() {
				case "required":
					errString += requiredTagErrStr
				case "alpha":
					errString += alphaTagErrStr
				case "max":
					errString += maxTagErrStr
				}
			case "LastName":
				errString += "last_name: "
				switch err.Tag() {
				case "required":
					errString += requiredTagErrStr
				case "alpha":
					errString += alphaTagErrStr
				case "max":
					errString += maxTagErrStr
				}
			}
			errString += "; "
		}

		return echo.NewHTTPError(http.StatusBadRequest, errString)
	}

	return nil
}

func ValidateUpdateReq(req *models.UpdateReq) error {
	if req.Password == "" && req.FirstName == "" && req.LastName == "" && req.Role == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "all fields cannot be empty")
	}

	err := Validate.Struct(req)
	if err != nil {
		var invalidValidationError *validator.InvalidValidationError
		if errors.As(err, &invalidValidationError) {
			logger.Custom.Error(err.Error())
			return models.ErrBackend
		}

		var errString string
		for _, err := range err.(validator.ValidationErrors) {
			switch err.StructField() {
			case "Id":
				errString += "id: required field;"
			case "Password":
				if req.Password == "" {
					break
				}
				errString += "password: "
				switch err.Tag() {
				case "my-passwords":
					var passConstraints []string
					temp := RegExpFails(req.Password)
					for i := range temp {
						passConstraints = append(passConstraints, temp[i]+"; ")
					}
					errString += strings.Join(passConstraints, ", ")
				}
				errString += "; "
			case "FirstName":
				if req.FirstName == "" {
					break
				}
				errString += "first_name: "
				switch err.Tag() {
				case "alpha":
					errString += alphaTagErrStr
				case "max":
					errString += maxTagErrStr
				}
				errString += "; "
			case "LastName":
				if req.LastName == "" {
					break
				}
				errString += "last_name: "
				switch err.Tag() {
				case "alpha":
					errString += alphaTagErrStr
				case "max":
					errString += maxTagErrStr
				}
				errString += "; "
			case "Role":
				if req.Role == "" {
					break
				}
				errString += "role: "
				switch err.Tag() {
				case "required":
					errString += requiredTagErrStr
				case "roles":
					errString += "invalid role"
				}
			}
		}

		if !(len(errString) > 0) {
			return nil
		}

		return echo.NewHTTPError(http.StatusBadRequest, errString)
	}

	return nil
}

// `^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[@$!%*?&])[A-Za-z\d@$!%*?&]{8,32}$`

func RegExpFails(trgt string) (res []string) {

	if !regexp.MustCompile(`[a-z]`).MatchString(trgt) {
		res = append(res, "lowercase letter(s) required")
	}

	if !regexp.MustCompile(`[A-Z]`).MatchString(trgt) {
		res = append(res, "uppercase letter(s) required")
	}

	if !regexp.MustCompile(`\d`).MatchString(trgt) {
		res = append(res, "digit(s) required")
	}

	if !regexp.MustCompile(fmt.Sprintf(`[%s]`, specialChars)).MatchString(trgt) {
		res = append(res, "special character(s) required")
	}

	if !regexp.MustCompile(`^[A-Za-z\d` + specialChars + `]+$`).MatchString(trgt) {
		res = append(res, "password contains unallowed character(s)")
	}

	if len(trgt) < 8 || len(trgt) > 32 {
		res = append(res, "password must be 8-32 chars long")
	}

	return res
}
