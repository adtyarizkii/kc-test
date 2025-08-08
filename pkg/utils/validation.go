package utils

import (
	"errors"
	"fmt"

	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

func HandleValidationError(err error, c echo.Context) error {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		errorsMap := make(map[string]string)
		for _, e := range ve {
			field := e.Field()
			tag := e.Tag()

			message := getErrorMessage(field, tag)
			errorsMap[field] = message
		}
		return c.JSON(http.StatusBadRequest, echo.Map{
			"validation_error": errorsMap,
		})
	}

	return c.JSON(http.StatusBadRequest, echo.Map{
		"error": err.Error(),
	})
}

func getErrorMessage(field, tag string) string {
	switch field {
	case "Email":
		return "Email tidak valid"
	case "Password":
		if tag == "min" {
			return "Password minimal 6 karakter"
		}
	case "Balance":
		if tag == "gte" {
			return "Saldo minimal harus Rp50.000"
		}
	case "Name":
		if tag == "required" {
			return "Nama wajib diisi"
		}
	case "Amount":
		if tag == "gte" {
			return "Minimal harus Rp50.000"
		}
	}
	return fmt.Sprintf("%s tidak valid", field)
}
