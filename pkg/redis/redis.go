package redis

import (
	"context"
	"distributed-payment-service/internal/config"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()

func NewClient(cfg config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: "",
		DB:       0,
	})
}
