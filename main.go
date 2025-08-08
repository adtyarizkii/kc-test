package main

import (
	"fmt"
	"kc-test/database"
	"kc-test/pkg/mysql"
	"kc-test/pkg/utils"
	"kc-test/routes"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Load env
	errEnv := godotenv.Load()
	if errEnv != nil {
		log.Fatal("Failed to load env file")
	} else {
		fmt.Println("Env success loaded.")
	}

	// Init DB
	mysql.DatabaseInit()

	// Auto migrate tabel
	database.RunMigration()

	// Init Echo
	e := echo.New()
	e.Validator = utils.NewValidator()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	// e.Use(middleware.CORS())

	routes.InitRoutes(e.Group("/api/v1"))

	e.Logger.Fatal(e.Start(":" + os.Getenv("PORT")))
}
