package controller

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	redisRepo RedisRepo
	proxy     *httputil.ReverseProxy
	metrics   Metrics
}

func NewController(redisRepo RedisRepo, metrics Metrics, backendURL string) *Controller {
	proxy, err := newProxy(backendURL)
	if err != nil {
		panic(err)
	}
	return &Controller{
		redisRepo: redisRepo,
		metrics:   metrics,
		proxy:     proxy,
	}
}

func newProxy(backendURL string) (*httputil.ReverseProxy, error) {
	target, err := url.Parse(backendURL)
	if err != nil {
		return nil, err
	}

	return httputil.NewSingleHostReverseProxy(target), nil
}

func (c *Controller) RateLimit(ctx *gin.Context) {
	now := time.Now()
	c.metrics.IncRequesTotal("/rateLimit")

	clientIP := ctx.ClientIP()

	allowed, err := c.redisRepo.RateLimit(ctx, clientIP)
	c.metrics.RecordRedisCheckDuration(float64(time.Since(now)))
	if err != nil {
		c.metrics.IncTotalError("redis_read")
		c.metrics.IncHTTPStatusCodeCounter("proxy_server", http.StatusText(http.StatusInternalServerError))
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	if !allowed {
		c.metrics.IncTotalError("limit_exceeded")
		c.metrics.IncHTTPStatusCodeCounter("proxy_server", http.StatusText(http.StatusTooManyRequests))
		ctx.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
			"error": "rate limit exceeded",
		})
		return
	}

	c.metrics.IncHTTPStatusCodeCounter("proxy_server", http.StatusText(http.StatusOK))
	c.proxy.ServeHTTP(ctx.Writer, ctx.Request)
	c.metrics.IncHTTPStatusCodeCounter("backend_server", http.StatusText(ctx.Writer.Status()))
	c.metrics.RecordRequestDuration(float64(time.Since(now)))
}
