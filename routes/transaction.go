package routes

import (
	"kc-test/handlers"
	"kc-test/pkg/middleware"
	"kc-test/pkg/mysql"
	"kc-test/repositories"

	"github.com/labstack/echo/v4"
)

func TransactionRoutes(g *echo.Group) {
	TransactionRepository := repositories.RepositoryTransaction(mysql.DB)
	UserRepository := repositories.RepositoryUser(mysql.DB)
	h := handlers.HandlerTransaction(TransactionRepository, UserRepository)

	g.GET("/transaction", middleware.Auth(h.GetTransactions))
	g.GET("/transaction/:id", middleware.Auth(h.GetTransaction))
	g.POST("/transaction/deposit", middleware.Auth(h.Deposit))
	g.POST("/transaction/withdraw", middleware.Auth(h.Withdraw))
	g.POST("/transaction/transfer", middleware.Auth(h.Transfer))

}
