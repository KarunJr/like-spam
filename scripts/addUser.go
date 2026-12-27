package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/KarunJr/like-spam/internal/postgres"
)

func main() {
	db, err := postgres.Connect()
	if err != nil {
		log.Fatal("Error connecting with database: ", err)
	}
	argsWithProg := os.Args
	if len(argsWithProg) < 2 {
		log.Fatal("Usage: go run ./scripts/addUser <total-users>")
	}

	total, err := strconv.Atoi(argsWithProg[1])
	if err != nil || total <= 0 {
		log.Fatal("Please provide a valid positive number")
	}
	query := "INSERT INTO users (username) VALUES ($1)"
	for i := 1; i <= total; i++ {
    name := fmt.Sprintf("username_%d", i)

    _, err := db.Exec(context.Background(), query, name)
    if err != nil {
        log.Fatalf("Failed at user %d: %v", i, err)
    }

    if i%10000 == 0 {
        fmt.Printf("Inserted: %d / %d\n", i, total)
    }
}
}
