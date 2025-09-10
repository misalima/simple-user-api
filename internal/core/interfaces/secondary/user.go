package secondary

import (
	"context"
	"simple-user-api/internal/core/domain"
)

type UserRepositoryPort interface {
	InsertUser(ctx context.Context, user domain.User) (domain.User, error)
	FetchUserByID(ctx context.Context, id int) (domain.User, error)
	FetchAllUsers(ctx context.Context) ([]domain.User, error)
	UpdateUser(ctx context.Context, user domain.User) (domain.User, error)
	DeleteUser(ctx context.Context, id int) error
}
