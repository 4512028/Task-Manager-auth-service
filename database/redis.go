package database

import (
	"context"
	"log"
	"time"

	config "github.com/4512028/auth-service/configs"
	"github.com/go-redis/redis/v8"
)

var Rdb *redis.Client

func InitRedis(cfg config.Config) {

	Rdb = redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddress,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := Rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("❌ Could not connect to Redis after 5 attempts: %v", err)

	}
	log.Println("✅ Connected to Redis:", cfg.RedisAddress)

}
