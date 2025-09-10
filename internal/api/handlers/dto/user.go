package dto

import (
	"simple-user-api/internal/core/domain"
	"time"
)

type CreateUserDTO struct {
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required,email"`
}

func (d *CreateUserDTO) ToDomain() domain.User {
	return domain.User{
		Name:      d.Name,
		Email:     d.Email,
		CreatedAt: time.Now(),
	}
}

// Esse é o DTO de resposta para o usuário
type UserResponseDTO struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// Função que converte um domain.User para UserResponseDTO
func FromDomainToResponseDTO(user domain.User) UserResponseDTO {
	return UserResponseDTO{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}
}
