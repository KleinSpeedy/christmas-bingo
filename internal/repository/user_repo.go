package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kleinspeedy/christmas-bingo/internal/models"
)

// UserRepository performs user persistence operations.
type UserRepository struct {
	database *sql.DB
}

// NewUserRepository creates a user repository backed by database.
func NewUserRepository(database *sql.DB) *UserRepository {
	return &UserRepository{database: database}
}

// Create inserts a user unless the username already exists.
func (r *UserRepository) Create(ctx context.Context, username, passwordHash string) (models.User, bool, error) {
	result, err := r.database.ExecContext(ctx,
		"INSERT INTO users (username, password_hash) VALUES (?, ?) ON CONFLICT(username) DO NOTHING",
		username, passwordHash)
	if err != nil {
		return models.User{}, false, fmt.Errorf("insert user: %w", err)
	}

	inserted, err := result.RowsAffected()
	if err != nil {
		return models.User{}, false, fmt.Errorf("read inserted user result: %w", err)
	}

	if inserted == 0 {
		return models.User{}, false, nil
	}

	user, _, err := r.FindByUsername(ctx, username)
	if err != nil {
		return models.User{}, false, fmt.Errorf("load created user: %w", err)
	}

	return user, true, nil
}

// FindByUsername returns a user and password hash for authentication.
func (r *UserRepository) FindByUsername(ctx context.Context, username string) (models.User, string, error) {
	var user models.User
	var passwordHash string

	err := r.database.QueryRowContext(ctx,
		"SELECT id, username, password_hash FROM users WHERE username = ?", username,
	).Scan(&user.ID, &user.Username, &passwordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, "", sql.ErrNoRows
		}

		return models.User{}, "", fmt.Errorf("find user by username: %w", err)
	}

	return user, passwordHash, nil
}
