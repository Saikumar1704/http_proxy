package controller

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	redisRepo RedisRepo
	proxy     *httputil.ReverseProxy
}

func NewController(redisRepo RedisRepo) *Controller {
	proxy, err := newProxy()
	if err != nil {
		panic(err)
	}
	return &Controller{
		redisRepo: redisRepo,
		proxy:     proxy,
	}
}

func newProxy() (*httputil.ReverseProxy, error) {
	target, err := url.Parse("http://localhost:9090")
	if err != nil {
		return nil, err
	}

	return httputil.NewSingleHostReverseProxy(target), nil
}

func (c *Controller) RateLimit(ctx *gin.Context) {
	clientIP := ctx.ClientIP()

	fmt.Println("clientIP", clientIP)

	allowed, err := c.redisRepo.RateLimit(ctx, clientIP, 5)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	if !allowed {
		ctx.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
			"error": "rate limit exceeded",
		})
		return
	}

	c.proxy.ServeHTTP(ctx.Writer, ctx.Request)
}
