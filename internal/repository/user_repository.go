package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	DB *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (r *UserRepository) AddUser(ctx context.Context, username string) error {
	query := "INSERT INTO users (username) VALUES ($1)"

	_, err := r.DB.Exec(ctx, query, username)
	return err	
}