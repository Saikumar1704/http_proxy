package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Saikumar1704/http_proxy.git/cmd/bootstrap"
)

func main() {

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	server := bootstrap.Initialize(ctx)
	bootstrap.StartTasks(ctx, server)
}
