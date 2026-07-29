package redis

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRepo struct {
	db                *redis.Client
	rateLimitWindowMS int64
	rateLimitMax      int64
	metrics           Metrics
}

type Metrics interface {
	CountRedisPoolConnections(state string, c float64)
}

func NewRedisRepo(redisClinet *redis.Client, metrics Metrics,
	rateLimitWindowMS, rateLimitMax int64) *RedisRepo {
	startRedisPoolMetrics(redisClinet, metrics)
	return &RedisRepo{
		db:                redisClinet,
		rateLimitWindowMS: rateLimitWindowMS,
		rateLimitMax:      rateLimitMax,
	}
}

func startRedisPoolMetrics(redisClinet *redis.Client, metrics Metrics) {
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			stats := redisClinet.PoolStats()
			metrics.CountRedisPoolConnections("total_connections", float64(stats.TotalConns))
			metrics.CountRedisPoolConnections("idle_connections", float64(stats.IdleConns))
			metrics.CountRedisPoolConnections("active_connections", float64(stats.TotalConns-stats.IdleConns))
		}
	}()
}

var slidingWindowScript = redis.NewScript(`
	redis.call('ZREMRANGEBYSCORE', KEYS[1], '-inf', ARGV[1] - ARGV[2])
	local count = redis.call('ZCARD', KEYS[1])
	if count < tonumber(ARGV[3]) then
		redis.call('ZADD', KEYS[1], ARGV[1], ARGV[4])
		return 1
	else
		return 0
	end
`)

func (r *RedisRepo) RateLimit(ctx context.Context, clinetID string) (bool, error) {
	key := fmt.Sprintf("ratelimit:%s", clinetID)
	now := time.Now().UnixMilli()

	// unique member even if two requests land on the same millisecond
	member := fmt.Sprintf("%d-%d", now, rand.Intn(1000000))

	result, err := slidingWindowScript.Run(
		ctx,
		r.db,
		[]string{key},
		now, r.rateLimitWindowMS, r.rateLimitMax, member,
	).Result()
	if err != nil {
		return false, fmt.Errorf("redis script error :%w", err)
	}

	allowed, ok := result.(int64)
	if !ok {
		return false, fmt.Errorf("unexpected result type from redis script")
	}

	return allowed == 1, nil
}
