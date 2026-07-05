package controller

import "context"

type RedisRepo interface {
	RateLimit(ctx context.Context, clinetID string, limit int64) (bool, error)
}
