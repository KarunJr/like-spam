package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient(addr, password string) (*redis.Client, error){
	// redisAddress := os.Getenv("REDIS_ADDRESS")
	// redisPassword := os.Getenv("REDIS_PASSWORD")
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       0,

		PoolSize:        100, // The base size of connection pool, it doesnt set the 100 connection immediately
		MinIdleConns:    10, // The no. of idle connections. That means 10 connections are established without any request
		MaxIdleConns:    50, // The max no, of idle connections. 
		ConnMaxIdleTime: 5 * time.Minute, 
		ConnMaxLifetime: 1 * time.Hour, // Connection older than maxlifetime gets removed/terminated/closed

		DialTimeout: 5 * time.Second, // Time to establishe new TCP connection, each connection hast to establish TCP connection if 3 ways handshake more than 5 sec than we will get timeout error
		ReadTimeout: 500 * time.Millisecond,
		WriteTimeout: 500 * time.Millisecond,
		PoolTimeout: 100 * time.Second, // Time a request can wait it exceeds the time than we got timeout error
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}

	return client, nil
}
