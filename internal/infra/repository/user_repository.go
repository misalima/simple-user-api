package repository

import (
	"context"
	"errors"
	"simple-user-api/internal/core/domain"
	"time"

	"github.com/jackc/pgx/v5"
)

type UserRepository struct {
	db *pgx.Conn
}

func NewUserRepository(db *pgx.Conn) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) InsertUser(ctx context.Context, user domain.User) (domain.User, error) {
	sql := `INSERT INTO users (name, email, created_at) VALUES ($1, $2, $3) RETURNING id`

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err := r.db.QueryRow(ctx, sql, user.Name, user.Email, user.CreatedAt).Scan(&user.ID)
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (r *UserRepository) FetchUserByID(ctx context.Context, id int) (domain.User, error) {
	sql := `SELECT id, name, email, created_at FROM users WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var user domain.User
	err := r.db.QueryRow(ctx, sql, id).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, errors.New("user not found")
		}
		return domain.User{}, err
	}

	return user, nil
}

func (r *UserRepository) FetchAllUsers(ctx context.Context) ([]domain.User, error) {
	sql := `SELECT id, name, email, created_at FROM users`

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
func (r *UserRepository) UpdateUser(ctx context.Context, user domain.User) (domain.User, error) {
	sql := `UPDATE users SET name = $1, email = $2 WHERE id = $3`

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmdTag, err := r.db.Exec(ctx, sql, user.Name, user.Email, user.ID)
	if err != nil {
		return domain.User{}, err
	}
	if cmdTag.RowsAffected() == 0 {
		return domain.User{}, errors.New("user not found")
	}
	return user, nil
}
func (r *UserRepository) DeleteUser(ctx context.Context, id int) error {
	sql := `DELETE FROM users WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmdTag, err := r.db.Exec(ctx, sql, id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return errors.New("user not found")
	}
	return nil
}
