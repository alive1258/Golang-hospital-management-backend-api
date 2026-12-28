package response

import (
	"net/http"

	"github.com/labstack/echo/v4"

	apperrors "hospital-management-api/internal/shared/errors"
)

type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

type ErrorBody struct {
	Code string `json:"code"`
}

type ErrorResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Error   ErrorBody `json:"error"`
}

func OK(c echo.Context, message string, data interface{}) error {
	return c.JSON(http.StatusOK, SuccessResponse{Success: true, Message: message, Data: data})
}

func Created(c echo.Context, message string, data interface{}) error {
	return c.JSON(http.StatusCreated, SuccessResponse{Success: true, Message: message, Data: data})
}

func OKPaginated(c echo.Context, message string, data interface{}, meta interface{}) error {
	return c.JSON(http.StatusOK, SuccessResponse{Success: true, Message: message, Data: data, Meta: meta})
}

func NoContent(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

func Error(c echo.Context, err error) error {
	if ae, ok := err.(*apperrors.AppError); ok {
		return c.JSON(ae.Status, ErrorResponse{
			Success: false,
			Message: ae.Message,
			Error:   ErrorBody{Code: ae.Code},
		})
	}
	return c.JSON(http.StatusInternalServerError, ErrorResponse{
		Success: false,
		Message: "Internal server error",
		Error:   ErrorBody{Code: "INTERNAL_ERROR"},
	})
}