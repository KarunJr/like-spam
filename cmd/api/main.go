package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/KarunJr/like-spam/internal/handler"
	"github.com/KarunJr/like-spam/internal/postgres"
	internalRedis "github.com/KarunJr/like-spam/internal/redis"
	"github.com/KarunJr/like-spam/internal/repository"
	"github.com/KarunJr/like-spam/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGTERM, syscall.SIGINT,
	)
	defer stop()

	log.Println("Connecting to postgres...")
	log.Println("Connecting to redis...")
	db, err := postgres.Connect()
	if err != nil {
		log.Fatal("Error connecting with database: ", err)
	}

	rdb, err := internalRedis.NewRedisClient("localhost:6379", "redis@doomsday")
	if err != nil {
		log.Fatal("Error connecting with redis: ", err)
	}

	log.Println("Connected to postgres...")
	log.Println("Connected to redis...")

	defer db.Close()
	defer rdb.Close()

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	postRepo := repository.NewPostRepository(db, rdb)
	postService := service.NewPostService(postRepo)
	postHandler := handler.NewPostHandler(postService)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /adduser", userHandler.AddUser)
	mux.HandleFunc("POST /addpost", postHandler.AddPost)
	mux.HandleFunc("POST /postlikes", postHandler.PostLikes)
	mux.HandleFunc("GET /like/{post_id}", postHandler.GetLikeByPostId)
	mux.HandleFunc("GET /totallike/{post_id}", postHandler.GetTotalLikeInPostByPostId)

	go startPostLikeWorker(ctx, db, rdb)

	server := &http.Server{
		Addr:    ":8090",
		Handler: mux,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server Error: %v", err)
		}
	}()
	<-ctx.Done()
	log.Println("Shutdown signal received, stopping server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	db.Close()
	rdb.Close()
	log.Println("Closing connection with Database")
	log.Println("Closing connection with Redis")
	log.Println("Server shutdown gracefully! Thank you")
}

func startPostLikeWorker(ctx context.Context, db *pgxpool.Pool, rdb *redis.Client) {
	// time.Sleep()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Println("Post like worker stopped")
			return
		case <-ticker.C:
			processDirtyPost(ctx, db, rdb)
		}
	}
}

func processDirtyPost(ctx context.Context, db *pgxpool.Pool, rdb *redis.Client) {
	dirtyPost, err := rdb.SPop(ctx, "posts:likes:dirty").Result()
	if err == redis.Nil {
		return

	}
	if err != nil {
		log.Printf("Failed to fetch dirty post: %v", err)
		return
	}
	key := fmt.Sprintf("post:%s:likes", dirtyPost)

	userIds, err := rdb.SMembers(ctx, key).Result()

	if err != nil {
		log.Printf("Failed to fetch likes: %v", err)
		return
	}

	query := `
        INSERT INTO post_likes (post_id, user_id)
        VALUES ($1, $2)
        ON CONFLICT (post_id, user_id) DO NOTHING;
    `

	for _, userId := range userIds {
		_, err := db.Exec(ctx, query, dirtyPost, userId)

		if err != nil {
			log.Printf("Failed to add like in post=%s from user=%s: %v", dirtyPost, userId, err)
			continue
		}

		if err := rdb.SRem(ctx, key, userId).Err(); err != nil {
			log.Printf("Failed to remove processed user: %v", err)
		}
	}

}
