package main

import (
	"simple-user-api/internal/api"
	"simple-user-api/internal/api/handlers"
	"simple-user-api/internal/core/services"
	"simple-user-api/internal/infra/repository"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	db := repository.GetDBConnection("postgres://admin:password123@localhost:5432/userdb?sslmode=disable")
	defer repository.CloseDBConnection(db)

	userRepository := repository.NewUserRepository(db)
	userServices := services.NewUserService(userRepository)
	userHandler := handlers.NewUserHandler(userServices)

	api.SetupMiddleware(e)
	api.SetupRoutes(e, userHandler)

	e.Logger.Fatal(e.Start(":8080"))
}
