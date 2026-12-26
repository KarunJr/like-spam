package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	internalredis "github.com/KarunJr/like-spam/internal/redis"
	"github.com/redis/go-redis/v9"
)

func main() {
	client,_:= internalredis.NewRedisClient("localhost:6379", "redis@doomsday")
	
	defer client.Close()
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatal("Redis connection failed:", err)
	}
	fmt.Println("Redis connected!")

	time.Sleep(5 * time.Second)
	printStats(client, "INITIAL")

	worker := 100
	request := 200
	var wg sync.WaitGroup
	start := time.Now()

	for i := range worker {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for range request{
				if err := client.Ping(ctx).Err(); err != nil {
					log.Printf("Worker %d ping error: %v\n", workerID, err)
				}
			}
		}(i)
	}
	wg.Wait()

	fmt.Println("\nTotal execution time:", time.Since(start))
	printStats(client, "AFTER LOAD")

	time.Sleep(3 * time.Second)

	printStats(client, "AFTER IDLE")
}

func printStats(client interface{
	PoolStats() *redis.PoolStats
}, label string) {
	stats := client.PoolStats()

	fmt.Printf("\n========== %s ==========\n", label)
	fmt.Println("Hits:       ", stats.Hits)
	fmt.Println("Misses:     ", stats.Misses)
	fmt.Println("Timeouts:   ", stats.Timeouts)
	fmt.Println("TotalConns: ", stats.TotalConns)
	fmt.Println("IdleConns:  ", stats.IdleConns)
	fmt.Println("StaleConns: ", stats.StaleConns)
}
