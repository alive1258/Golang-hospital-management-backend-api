package validator

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"

	apperrors "hospital-management-api/internal/shared/errors"
)

type CustomValidator struct {
	Validator *validator.Validate
}

func New() *CustomValidator {
	return &CustomValidator{Validator: validator.New()}
}

func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.Validator.Struct(i); err != nil {
		return apperrors.New("VALIDATION_ERROR", err.Error(), http.StatusUnprocessableEntity)
	}
	return nil
}

// BindAndValidate binds the JSON body and validates it.
func BindAndValidate(c echo.Context, payload interface{}) error {
	if err := c.Bind(payload); err != nil {
		return apperrors.New("BAD_REQUEST", "Invalid request payload", http.StatusBadRequest)
	}
	if err := c.Validate(payload); err != nil {
		return err
	}
	return nil
}