package validator

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

// CustomValidator adapts go-playground/validator to Echo's Validator interface.
type CustomValidator struct {
	validate *validator.Validate
}

// New creates a CustomValidator backed by go-playground/validator.
func New() *CustomValidator {
	return &CustomValidator{validate: validator.New()}
}

// Validate checks `validate:"..."` struct tags when handlers call c.Validate(&req).
func (cv *CustomValidator) Validate(i any) error {
	if err := cv.validate.Struct(i); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return nil
}
