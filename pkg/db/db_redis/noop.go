package db_redis

import (
	"context"
	"github.com/redis/go-redis/v9"
	"time"
)

type CacheInterface interface {
	Get(ctx context.Context, key string) *redis.StringCmd
	Set(ctx context.Context, key string, value any, expiration time.Duration) *redis.StatusCmd
	Del(ctx context.Context, keys ...string) *redis.IntCmd
}

type NoopCache struct{}

func (n *NoopCache) Get(ctx context.Context, key string) *redis.StringCmd { return &redis.StringCmd{} }
func (n *NoopCache) Set(ctx context.Context, key string, value any, expiration time.Duration) *redis.StatusCmd {
	return &redis.StatusCmd{}
}
func (n *NoopCache) Del(ctx context.Context, keys ...string) *redis.IntCmd { return &redis.IntCmd{} }
