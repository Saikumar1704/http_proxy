package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Controller interface {
	RateLimit(ctx *gin.Context)
}

type HTTPServer struct {
	controller Controller
	server     *http.Server
}

func NewServer(controller Controller) *HTTPServer {
	router := newRouter(controller)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", "8080"),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	return &HTTPServer{
		controller: controller,
		server:     server,
	}
}

func (s *HTTPServer) Start(ctx context.Context) {
	errCh := make(chan error, 1)

	go func() {
		if err := s.server.ListenAndServe(); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				errCh <- err
			}
		}
	}()

	select {
	case <-ctx.Done():
		// Create a forced deadline context for the cleanup phase
		// This gives active requests a maximum of 10 seconds to finish processing
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.server.Shutdown(shutdownCtx); err != nil {
			fmt.Printf("Server forced to shutdown prematurely: %v\n", err)
		}

		fmt.Println("Gracefull shutdown")
	case e := <-errCh:
		fmt.Printf("Unexpected error encountered :%s\n", e.Error())
	}
}

func newRouter(controller Controller) *gin.Engine {
	router := gin.Default()

	router.GET("/ping", func(ctx *gin.Context) {
		ctx.String(http.StatusOK, "pong")
	})

	router.Any("/*proxyPath", controller.RateLimit)

	return router
}
