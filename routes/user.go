package routes

import (
	"kc-test/handlers"
	"kc-test/pkg/middleware"
	"kc-test/pkg/mysql"
	"kc-test/repositories"

	"github.com/labstack/echo/v4"
)

func UserRoutes(g *echo.Group) {
	userRepository := repositories.RepositoryAuth(mysql.DB)
	h := handlers.HandlerUser(userRepository)

	g.GET("/user", middleware.Auth(h.FindUsers))
	g.GET("/user/balance", middleware.Auth(h.GetBalance))
	g.GET("/user/:id", middleware.Auth(h.GetUser))
	g.PATCH("/user/:id", middleware.Auth(h.UpdateUser))
	g.DELETE("/user/:id", middleware.Auth(h.DeleteUser))
}
