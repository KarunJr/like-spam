package main

import (
	"context"
	"fmt"

	"github.com/KarunJr/like-spam/internal/redis"
)

func main() {
	rdb := redis.NewRedisClient("localhost:6379", "redis@doomsday")
	err := rdb.Set(context.Background(), "name", "karun ghimire", 0).Err()
	if err != nil {
		panic(err)
	}

	val, err := rdb.Get(context.Background(), "name").Result()

	if err != nil {
		panic(err)
	}

	fmt.Println(val)
}
