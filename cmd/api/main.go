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

/*
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

const (
	postID      = "63ce9b24-7c0b-4f9e-a506-637a403ab731"
	endpoint    = "http://localhost:8090/postlikes"
	workerCount = 20 // Number of concurrent persistent TCP connections
)

func main() {
	// Configure HTTP client to reuse TCP connections across workers
	transport := &http.Transport{
		MaxIdleConns:        workerCount,
		MaxIdleConnsPerHost: workerCount,
		IdleConnTimeout:     90 * time.Second,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	jobs := make(chan string, 1000)
	var wg sync.WaitGroup
	var successCount, failCount atomic.Int64
	start := time.Now()

	// Start worker pool
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for userID := range jobs {
				payload := fmt.Sprintf(`{"postId":"%s","userId":"%s"}`, postID, userID)
				req, err := http.NewRequest("POST", endpoint, bytes.NewBufferString(payload))
				if err != nil {
					failCount.Add(1)
					continue
				}
				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				if err != nil {
					failCount.Add(1)
					continue
				}
				// Must drain and close body so Go reuses the TCP connection
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()

				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					curr := successCount.Add(1)
					if curr%50000 == 0 {
						fmt.Printf("Processed %d requests (elapsed: %v)\n", curr, time.Since(start).Round(time.Second))
					}
				} else {
					failCount.Add(1)
				}
			}
		}()
	}

	// Stream UUIDs line-by-line from stdin (no 1M-row RAM spike)
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		id := scanner.Text()
		if id != "" {
			jobs <- id
		}
	}
	close(jobs)
	wg.Wait()

	fmt.Printf("Done in %v! Success: %d | Failed: %d\n",
		time.Since(start).Round(time.Second), successCount.Load(), failCount.Load())
}
// docker exec -i docker-postgres-1 psql -U karun -d X_DB -t -A -c "SELECT id FROM users;" | go run scripts/spam.go

*/
