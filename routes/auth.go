package routes

import (
	"kc-test/handlers"
	"kc-test/pkg/mysql"
	"kc-test/repositories"

	"github.com/labstack/echo/v4"
)

func AuthRoutes(g *echo.Group) {
	authRepository := repositories.RepositoryAuth(mysql.DB)
	h := handlers.HandlerAuth(authRepository)

	g.POST("/register", h.Register)
	g.POST("/login", h.Login)
}
