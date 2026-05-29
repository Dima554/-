package cache

import (
	"context"
	"time"
)

type Cache[K any, V any] interface {
	Get(ctx context.Context, key K) (V, bool, error)
	Set(ctx context.Context, key K, value V, expiration time.Duration) error
	FlushAll(ctx context.Context) error
	Delete(ctx context.Context, key K) error
}
