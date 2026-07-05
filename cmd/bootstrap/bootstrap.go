package bootstrap

import (
	"context"
	"sync"

	"github.com/Saikumar1704/http_proxy.git/internal/controller"
	"github.com/Saikumar1704/http_proxy.git/internal/server"
	"github.com/Saikumar1704/http_proxy.git/internal/storage"
	"github.com/Saikumar1704/http_proxy.git/internal/storage/redis"
)

func Initialize(ctx context.Context) *server.HTTPServer {
	redisCon, err := storage.Connection(ctx)
	if err != nil {
		panic(err)
	}

	repo := redis.NewRedisRepo(redisCon)

	controller := controller.NewController(repo)

	httpServer := server.NewServer(controller)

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
