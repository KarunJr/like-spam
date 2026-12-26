package main

import (
	"log"
	"net/http"

	"github.com/KarunJr/like-spam/internal/handler"
	"github.com/KarunJr/like-spam/internal/postgres"
	"github.com/KarunJr/like-spam/internal/redis"
	"github.com/KarunJr/like-spam/internal/repository"
	"github.com/KarunJr/like-spam/internal/service"
)

func main() {
	log.Println("Connecting to postgres...")
	log.Println("Connecting to redis...")
	db, err := postgres.Connect()
	if err != nil{
		log.Fatal("Error connecting with database: ", err)
	}

	rdb, err := redis.NewRedisClient("localhost:6379", "redis@doomsday")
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

	postRepo := repository.NewPostRepository(db)
	postService := service.NewPostService(postRepo)
	postHandler := handler.NewPostHandler(postService)

	mux := http.NewServeMux();

	mux.HandleFunc("POST /adduser", userHandler.AddUser)
	mux.HandleFunc("POST /addpost", postHandler.AddPost)
	mux.HandleFunc("POST /postlikes", postHandler.PostLikes)
	mux.HandleFunc("GET /like/{post_id}", postHandler.GetLikeByPostId)
	mux.HandleFunc("GET /totallike/{post_id}", postHandler.GetTotalLikeInPostByPostId)


	log.Println("Server running on :8090")

	
	if err := http.ListenAndServe(":8090", mux); err != nil {
		log.Fatal("Server Error: ", err)
	}
}
