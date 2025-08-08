package routes

import (
	"github.com/labstack/echo/v4"
)

func InitRoutes(g *echo.Group) {
	AuthRoutes(g)
	UserRoutes(g)
	TransactionRoutes(g)
}
