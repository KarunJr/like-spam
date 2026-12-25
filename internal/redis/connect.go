package redis

import (
	"time"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient(addr, password string) *redis.Client{
	// redisAddress := os.Getenv("REDIS_ADDRESS")
	// redisPassword := os.Getenv("REDIS_PASSWORD")
	return redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       0,

		PoolSize:        100,
		MinIdleConns:    10,
		MaxIdleConns:    50,
		ConnMaxIdleTime: 5 * time.Minute,
		ConnMaxLifetime: 1 * time.Hour,

		DialTimeout: 5 * time.Second,
		ReadTimeout: 500 * time.Millisecond,
		WriteTimeout: 500 * time.Millisecond,
		PoolTimeout: 1 * time.Second,
	})
}
