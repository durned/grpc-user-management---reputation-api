package sanitize

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strings"

	"3.1/internal/logger"
	"3.1/internal/models"

	"github.com/dlclark/regexp2"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

var validate *validator.Validate

func init() {
	validate = validator.New()

	// https://github.com/go-playground/validator/blob/a947377040f8ebaee09f20d09a745ec369396793/_examples/struct-level/main.go#L68
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// https://github.com/go-playground/validator/blob/a947377040f8ebaee09f20d09a745ec369396793/_examples/custom-validation/main.go#L20
	if err := validate.RegisterValidation("my-passwords", ValidatePassword); err != nil {
		panic(err)
	}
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
	err := validate.Struct(req)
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
				errString += "; "
			case "Password":
				errString += "password: "
				switch err.Tag() {
				case "required":
					errString += "required field; "
				case "my-passwords":
					var passConstraints string
					temp := RegExpFails(req.Password)
					for i := range temp {
						passConstraints += temp[i] + "; "
					}
					errString += passConstraints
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
				errString += "; "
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
				errString += "; "
			}
		}

		return echo.NewHTTPError(http.StatusBadRequest, errString)
	}

	return nil
}

func ValidateUpdateReq(req *models.UpdateReq) error {
	if req.Password == "" && req.FirstName == "" && req.LastName == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "all fields cannot be empty")
	}

	err := validate.Struct(req)
	if err != nil {
		var invalidValidationError *validator.InvalidValidationError
		if errors.As(err, &invalidValidationError) {
			logger.Custom.Error(err.Error())
			return models.ErrBackend
		}

		var errString string
		for _, err := range err.(validator.ValidationErrors) {
			switch err.StructField() {
			case "Password":
				if req.Password == "" {
					break
				}
				errString += "password: "
				switch err.Tag() {
				case "my-passwords":
					var passConstraints string
					temp := RegExpFails(req.Password)
					for i := range temp {
						passConstraints += temp[i] + "; "
					}
					errString += passConstraints
				}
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
			}
		}

		if !(len(errString) > 0) {
			return nil
		}

		errString = errString[:len(errString)-1]
		return echo.NewHTTPError(http.StatusBadRequest, errString)
	}

	return nil
}

// `^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[@$!%*?&])[A-Za-z\d@$!%*?&]{8,32}$`

func RegExpFails(trgt string) (res []string) {
	// Should I send all the problems right away?
	switch {
	case !regexp.MustCompile(`[a-z]`).MatchString(trgt):
		res = append(res, "lowercase letter(s) required")
	case !regexp.MustCompile(`[A-Z]`).MatchString(trgt):
		res = append(res, "uppercase letter(s) required")
	case !regexp.MustCompile(`\d`).MatchString(trgt):
		res = append(res, "digit(s) required")
	case !regexp.MustCompile(fmt.Sprintf(`[%s]`, specialChars)).MatchString(trgt):
		res = append(res, "special character(s) required")
	case !regexp.MustCompile(`^[A-Za-z\d` + specialChars + `]+$`).MatchString(trgt):
		res = append(res, "password contains unallowed character(s)")
	case len(trgt) < 8, len(trgt) > 32:
		res = append(res, "password must be 8-32 chars long")
	}

	return res
}
