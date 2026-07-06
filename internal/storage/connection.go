package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func Connection(ctx context.Context, addr string, db, poolSize int) (*redis.Client, error) {
	opts := redis.Options{
		Addr: addr, // Redis server address
		DB:   db,

		PoolSize:     poolSize,        // Max active connections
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
