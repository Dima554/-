package cache

import (
	"context"
	"sync"
	"time"
)

type item[V any] struct {
	value     V
	expiresAt time.Time
}

type InMemoryCache[K comparable, V any] struct {
	data map[K]item[V]
	mu   sync.RWMutex
}

func NewInMemoryCache[K comparable, V any]() *InMemoryCache[K, V] {
	cache := &InMemoryCache[K, V]{
		data: make(map[K]item[V]),
	}
	go cache.ProcessClear()
	return cache
}

func (c *InMemoryCache[K, V]) ProcessClear() {
	ticker := time.NewTicker(time.Second * 60)
	for {
		select {
		case <-ticker.C:
			c.mu.RLock()
			for key, val := range c.data {
				if time.Now().After(val.expiresAt) {
					delete(c.data, key)
				}
			}
			c.mu.RUnlock()
		}
	}
}

func (c *InMemoryCache[K, V]) Get(ctx context.Context, key K) (V, bool, error) {
	var value V
	select {
	case <-ctx.Done():
		return value, false, ctx.Err()
	default:
		c.mu.RLock()
		defer c.mu.RUnlock()
		val, ok := c.data[key]
		if !ok {
			return value, false, nil
		}
		if time.Now().After(val.expiresAt) {
			return value, false, nil
		}
		return val.value, true, nil
	}
}

func (c *InMemoryCache[K, V]) Set(ctx context.Context, key K, value V, expiration time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		c.mu.Lock()
		defer c.mu.Unlock()
		c.data[key] = item[V]{
			value:     value,
			expiresAt: time.Now().Add(expiration),
		}
	}
	return nil
}

func (c *InMemoryCache[K, V]) Delete(ctx context.Context, key K) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		c.mu.Lock()
		defer c.mu.Unlock()
		delete(c.data, key)
	}

	return nil
}

func (c *InMemoryCache[K, V]) FlushAll(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		c.mu.Lock()
		defer c.mu.Unlock()
		c.data = make(map[K]item[V])
	}
	return nil
}
