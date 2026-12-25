package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostRepository struct {
	DB *pgxpool.Pool
}

func NewPostRepository(db *pgxpool.Pool) *PostRepository{
	return &PostRepository{
		DB: db,
	}
}

func (r *PostRepository) AddPost(ctx context.Context, postedBy string, content string) error{
	query := "INSERT INTO posts (posted_by, content) VALUES ($1, $2)"

	_, err := r.DB.Exec(ctx, query, postedBy, content);

	return err
}

func (r *PostRepository) PostLikes(ctx context.Context, postId string, userId string) error{
	query := "INSERT INTO post_likes (post_id, user_id) VALUES ($1, $2)"

	_, err := r.DB.Exec(ctx, query, postId, userId);

	return err
}

func (r *PostRepository) GetLikeByPostId(ctx context.Context, postId string) error{
	query := "SELECT  u.id, u.username FROM post_likes pl JOIN users u ON pl.user_id=u.id WHERE pl.post_id=$1"

	rows, err := r.DB.Query(ctx, query, postId);

	if err != nil {
		return  err
	}
	defer rows.Close()

	usernameMap := make(map[string]string)
	for rows.Next() {
		var id string
		var username string
		if err := rows.Scan(&id, &username); err != nil {
			return err
		}
		usernameMap[id] = username
	}

	if err := rows.Err(); err != nil {
		return err
	}
	return err
}