package api

import (
	"simple-user-api/internal/api/handlers"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func SetupMiddleware(e *echo.Echo) {
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
}

func SetupRoutes(e *echo.Echo, handler *handlers.UserHandler) {
	e.POST("/users", handler.CreateUser)
	e.GET("/users/:id", handler.GetUserByID)
	e.GET("/users", handler.GetAllUsers)
	e.PUT("/users/:id", handler.UpdateUser)
	e.DELETE("/users/:id", handler.DeleteUser)
}
