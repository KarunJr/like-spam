package service

import (
	"context"
	"fmt"

	"github.com/KarunJr/like-spam/internal/repository"
)


type UserService struct {
	Repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		Repo: repo,
	}
}

func (s *UserService) AddUser(ctx context.Context, username string) error {
	if username == "" {
		return fmt.Errorf("Username required!")
	}

	return s.Repo.AddUser(ctx, username)
}