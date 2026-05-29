package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

type RedisCacheClient[K comparable, V any] struct {
	client *redis.Client
}

func NewRedisCacheClient[K comparable, V any](client *redis.Client) *RedisCacheClient[K, V] {
	return &RedisCacheClient[K, V]{
		client: client,
	}
}

func DefaultRedisCacheClient[K comparable, V any]() *RedisCacheClient[K, V] {
	client := redis.NewClient(&redis.Options{
		Addr:     viper.GetString("redis.host"),
		Password: viper.GetString("redis.password"),
		DB:       viper.GetInt("redis.db"),
	})
	return NewRedisCacheClient[K, V](client)
}

func (c *RedisCacheClient[K, V]) Get(ctx context.Context, key K) (value V, ok bool, err error) {
	keyStr := fmt.Sprintf("%v", key)

	cmd := c.client.Get(ctx, keyStr)
	result, err := cmd.Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return value, false, nil
		}
		return value, false, err
	}

	err = json.Unmarshal([]byte(result), &value)
	if err != nil {
		return value, false, err
	}

	return value, true, nil
}

func (c *RedisCacheClient[K, V]) Set(ctx context.Context, key K, value V, expiration time.Duration) error {
	keyStr := fmt.Sprintf("%v", key)
	valueBytes, err := json.Marshal(value)
	if err != nil {
		return err
	}
	cmd := c.client.Set(ctx, keyStr, valueBytes, expiration)
	return cmd.Err()
}

func (c *RedisCacheClient[K, V]) FlushAll(ctx context.Context) error {
	cmd := c.client.FlushAll(ctx)
	return cmd.Err()
}

func (c *RedisCacheClient[K, V]) Delete(ctx context.Context, key K) error {
	keyStr := fmt.Sprintf("%v", key)
	cmd := c.client.Del(ctx, keyStr)
	return cmd.Err()
}
