package redis

import (
	"context"

	"github.com/redis/go-redis/v9"

	"godb/github.com/config"
)

var Rdb *redis.Client

func Init(cfg *config.RedisConfig) error {

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return err
	}

	Rdb = client

	return nil
}
