package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type PostRepository struct {
	DB *pgxpool.Pool
	RDB *redis.Client
}

func NewPostRepository(db *pgxpool.Pool, rdb *redis.Client) *PostRepository{
	return &PostRepository{
		DB: db,
		RDB: rdb,
	}
}

func (r *PostRepository) AddPost(ctx context.Context, postedBy string, content string) error{
	query := "INSERT INTO posts (posted_by, content) VALUES ($1, $2)"

	_, err := r.DB.Exec(ctx, query, postedBy, content);

	return err
}

func (r *PostRepository) PostLikes(ctx context.Context, postId string, userId string) error{
	key := fmt.Sprintf("post:%s:likes", postId)

	pipe := r.RDB.TxPipeline()

	pipe.SAdd(ctx, key, userId)
	pipe.SAdd(ctx, "posts:likes:dirty", postId)
	fmt.Println("Redis hit")
	letsee, err := pipe.Exec(ctx)
	
	fmt.Println("Redis hit", letsee)
	return err
}

func (r *PostRepository) GetLikeByPostId(ctx context.Context, postId string) (map[string]string, error) {
	query := "SELECT  u.id, u.username FROM post_likes pl JOIN users u ON pl.user_id=u.id WHERE pl.post_id=$1"

	rows, err := r.DB.Query(ctx, query, postId);

	if err != nil {
		return  nil, err
	}
	defer rows.Close()

	usernameMap := make(map[string]string)
	for rows.Next() {
		var id string
		var username string
		if err := rows.Scan(&id, &username); err != nil {
			return nil, err
		}
		usernameMap[id] = username
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return usernameMap, err
}

func (r *PostRepository) GetTotalLikeInPostByPostId(ctx context.Context, postId string) (int64, error) {
	query := "SELECT COUNT(user_id) FROM post_likes pl WHERE pl.post_id=$1 GROUP BY(pl.post_id)"

	rows, err := r.DB.Query(ctx, query, postId)

	if err != nil {
		return 0, err
	} 

	defer rows.Close()

	var totalLikes int64
	for rows.Next() {
		if err := rows.Scan(&totalLikes); err != nil {
			return 0, err
		}
	}

	if err := rows.Err(); err != nil {
		return 0, err
	}
	return totalLikes, nil
}