package services

import (
	"context"
	"simple-user-api/internal/core/domain"
	"simple-user-api/internal/core/interfaces/secondary"
)

type UserService struct {
	repo secondary.UserRepositoryPort
}

func NewUserService(repo secondary.UserRepositoryPort) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	return s.repo.InsertUser(ctx, user)
}

func (s *UserService) GetUserByID(ctx context.Context, id int) (domain.User, error) {
	return s.repo.FetchUserByID(ctx, id)
}

func (s *UserService) GetAllUsers(ctx context.Context) ([]domain.User, error) {
	return s.repo.FetchAllUsers(ctx)
}

func (s *UserService) UpdateUser(ctx context.Context, user domain.User) (domain.User, error) {
	return s.repo.UpdateUser(ctx, user)
}

func (s *UserService) DeleteUser(ctx context.Context, id int) error {
	return s.repo.DeleteUser(ctx, id)
}
