package config

import (
	"github.com/caarlos0/env/v11"
)

var Cfg Config

type Config struct {
	RedisAddr     string `env:"REDIS_ADDR,requied"`
	RedisPoolSize int    `env:"REDIS_POOL_SIZE" envDefault:"10"`

	ServerPort string `env:"SERVER_PORT" envDefault:"8080"`
	BackendURL string `env:"BACKEND_URL,required"`

	RateLimitWindowMS int64 `env:"RATE_LIMIT_WINDOW_MS" envDefault:"1m"`
	RateLimitMax      int64 `env:"RATE_LIMIT_MAX" envDefault:"5"`
}

func Load() {
	var cfg Config

	if err := env.Parse(cfg); err != nil {
		panic(err)
	}

	Cfg = cfg
}
