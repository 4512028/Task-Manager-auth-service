package database

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

var Rdb *redis.Client

func InitRedis() {
	addr := getEnv("REDIS_ADDR", "localhost:6379")
	password := getEnv("REDIS_PASSWORD", "")
	dbStr := getEnv("REDIS_DB", "0")

	// Convert DB string to integer
	db, err := strconv.Atoi(dbStr)
	if err != nil {
		db = 0
	}

	Rdb = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for i := 1; i <= 5; i++ {
		_, err := Rdb.Ping(ctx).Result()
		if err == nil {
			log.Println("✅ Connected to Redis:", addr)
			return
		}
		log.Printf("⚠️ Redis connection failed (attempt %d/5): %v", i, err)
		time.Sleep(2 * time.Second)
	}

	log.Fatalf("❌ Could not connect to Redis after 5 attempts: %v", err)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
