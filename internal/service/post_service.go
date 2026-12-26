package service

import (
	"context"
	"fmt"

	"github.com/KarunJr/like-spam/internal/repository"
)

type PostService struct {
	Repo *repository.PostRepository
}

func NewPostService(repo *repository.PostRepository) *PostService{
	return &PostService{
		Repo: repo,
	}
}

func (p *PostService) AddPost(ctx context.Context, postedBy string, content string) error {
	if postedBy == "" || content == "" {
		return fmt.Errorf("Invalid payload!")
	}

	return p.Repo.AddPost(ctx, postedBy, content)
}

func (p *PostService) PostLikes(ctx context.Context, postId string, userId string) error {
	if postId == "" || userId == "" {
		return fmt.Errorf("Invalid payload!")
	}

	return p.Repo.PostLikes(ctx, postId, userId)
}

func (p *PostService) GetLikeByPostId(ctx context.Context, postId string) (map[string]string, error) {
	if postId == ""{
		return nil, fmt.Errorf("Invalid payload!")
	}

	return p.Repo.GetLikeByPostId(ctx, postId)
}

func (p *PostService) GetTotalLikeInPostByPostId(ctx context.Context, postId string) (int64, error) {
	if postId == ""{
		return 0, fmt.Errorf("Invalid payload!")
	}

	return p.Repo.GetTotalLikeInPostByPostId(ctx, postId)
}