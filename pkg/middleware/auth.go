package middleware

import (
	"kc-test/models"
	jwtToken "kc-test/pkg/jwt"
	"kc-test/pkg/mysql"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

func Auth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		authHeader := c.Request().Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Invalid token"})
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwtToken.DecodeToken(tokenStr)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Unauthorized!"})
		}

		userIDFloat, ok := claims["id"].(float64)
		if !ok {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Invalid token payload"})
		}

		userID := uint(userIDFloat) // assuming your model uses uint for ID

		// ambil user dari DB
		var user models.User
		if err := mysql.DB.First(&user, userID).Error; err != nil {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "User login not found"})
		}

		// inject user ke context
		c.Set("user", &user)

		return next(c)
	}
}
