package bootstrap

import (
	"context"

	"sync"

	"github.com/Saikumar1704/rate_limiter_proxy/cmd/config"
	"github.com/Saikumar1704/rate_limiter_proxy/internal/controller"
	"github.com/Saikumar1704/rate_limiter_proxy/internal/metrics"
	"github.com/Saikumar1704/rate_limiter_proxy/internal/server"
	"github.com/Saikumar1704/rate_limiter_proxy/internal/storage"
	"github.com/Saikumar1704/rate_limiter_proxy/internal/storage/redis"
)

func Initialize(ctx context.Context) *server.HTTPServer {

	m := metrics.NewMetrics("proxy-server", "instance1")

	redisCon, err := storage.Connection(
		ctx,
		config.Cfg.RedisAddr,
		config.Cfg.RedisPoolSize,
		config.Cfg.RedisPoolSize,
	)
	if err != nil {
		panic(err)
	}

	repo := redis.NewRedisRepo(
		redisCon,
		m,
		config.Cfg.RateLimitWindowMS,
		config.Cfg.RateLimitMax,
	)

	controller := controller.NewController(repo, m, config.Cfg.BackendURL)

	httpServer := server.NewServer(controller, config.Cfg.ServerPort)

	return httpServer
}

type Task interface {
	Start(ctx context.Context)
}

func StartTasks(ctx context.Context, tasks ...Task) {
	var wg sync.WaitGroup

	wg.Add(len(tasks))
	for _, task := range tasks {

		go func() {
			defer wg.Done()

			if task == nil {
				return
			}
			task.Start(ctx)
		}()
	}
	wg.Wait()
}
