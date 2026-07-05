package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func Connection(ctx context.Context) (*redis.Client, error) {
	opts := redis.Options{
		Addr: "localhost:6379", // Redis server address
		DB:   0,

		PoolSize:     10,              // Max active connections
		MinIdleConns: 3,               // Minimum idle connections
		DialTimeout:  5 * time.Second, // Timeout for establishing connections
	}
	rdb := redis.NewClient(&opts)
	// defer rdb.Close()

	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		return nil, err
	}

	fmt.Printf("Connected successfully! Server responded: %s\n", pong)
	return rdb, nil
}
