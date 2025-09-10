package handlers

import (
	"simple-user-api/internal/api/handlers/dto"
	"simple-user-api/internal/core/interfaces/primary"
	"strconv"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	userService primary.UserServicePort
}

func NewUserHandler(userService primary.UserServicePort) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) CreateUser(e echo.Context) error {
	var req dto.CreateUserDTO
	if err := e.Bind(&req); err != nil {
		return e.JSON(400, map[string]string{"error": "Invalid request"})
	}

	ctx := e.Request().Context()
	user, err := h.userService.CreateUser(ctx, req.ToDomain())
	if err != nil {
		return e.JSON(500, map[string]string{"error": "Failed to create user"})
	}

	return e.JSON(201, dto.FromDomainToResponseDTO(user))
}

func (h *UserHandler) GetUserByID(e echo.Context) error {
	idParam := e.Param("id")
	if idParam == "" {
		return e.JSON(400, map[string]string{"error": "ID is required"})
	}
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return e.JSON(400, map[string]string{"error": "Invalid ID"})
	}
	ctx := e.Request().Context()
	user, err := h.userService.GetUserByID(ctx, id)
	if err != nil {
		return e.JSON(404, map[string]string{"error": "User not found"})
	}
	return e.JSON(200, dto.FromDomainToResponseDTO(user))
}

func (h *UserHandler) GetAllUsers(e echo.Context) error {
	ctx := e.Request().Context()
	users, err := h.userService.GetAllUsers(ctx)
	if err != nil {
		return e.JSON(500, map[string]string{"error": "Failed to fetch users"})
	}
	var resp []dto.UserResponseDTO
	for _, user := range users {
		resp = append(resp, dto.FromDomainToResponseDTO(user))
	}
	return e.JSON(200, resp)
}

func (h *UserHandler) UpdateUser(e echo.Context) error {
	idParam := e.Param("id")
	if idParam == "" {
		return e.JSON(400, map[string]string{"error": "ID is required"})
	}
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return e.JSON(400, map[string]string{"error": "Invalid ID"})
	}
	var req dto.CreateUserDTO
	if err := e.Bind(&req); err != nil {
		return e.JSON(400, map[string]string{"error": "Invalid request"})
	}
	ctx := e.Request().Context()
	user := req.ToDomain()
	user.ID = id
	updatedUser, err := h.userService.UpdateUser(ctx, user)
	if err != nil {
		return e.JSON(500, map[string]string{"error": "Failed to update user"})
	}
	return e.JSON(200, dto.FromDomainToResponseDTO(updatedUser))
}

func (h *UserHandler) DeleteUser(e echo.Context) error {
	idParam := e.Param("id")
	if idParam == "" {
		return e.JSON(400, map[string]string{"error": "ID is required"})
	}
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return e.JSON(400, map[string]string{"error": "Invalid ID"})
	}
	ctx := e.Request().Context()
	err = h.userService.DeleteUser(ctx, id)
	if err != nil {
		return e.JSON(500, map[string]string{"error": "Failed to delete user"})
	}
	return e.NoContent(204)
}
