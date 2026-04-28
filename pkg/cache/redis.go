package cache

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// Config holds the Redis connection parameters.
type Config struct {
	Host     string
	Port     string
	Password string
	DB       int
}

// Connect creates and pings a Redis client.
// Returns (nil, nil) if the address is empty — cache is optional.
func Connect(cfg Config) (*redis.Client, error) {
	if cfg.Host == "" {
		log.Println("[cache] Redis not configured — running without cache")
		return nil, nil
	}

	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  3 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("cache.Connect: ping: %w", err)
	}

	log.Println("[cache] connected to Redis")
	return client, nil
}
