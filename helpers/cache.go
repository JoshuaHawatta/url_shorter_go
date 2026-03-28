package helpers

import (
	"fmt"
	"sync"
	"time"

	gocache "github.com/patrickmn/go-cache"
)

const (
	tenMinutes    = 10 * time.Minute
	twentyMinutes = 20 * time.Minute
)

var (
	instance *gocache.Cache
	once     sync.Once
)

// interface (public)
type Cache[T any] interface {
	Get(key string) (T, bool)
	Set(key string, value T, duration time.Duration)
	Delete(key string)
}

// implementation (private)
type cache[T any] struct {
	cache *gocache.Cache
}

// constructor
func NewCacheService[T any]() Cache[T] {
	return &cache[T]{getUniqueInstance()}
}

func (c *cache[T]) Get(key string) (T, bool) {
	val, ok := c.cache.Get(c.buildKey(key))

	if !ok {
		var zero T
		return zero, false
	}

	typed, ok := val.(T)

	if !ok {
		var zero T
		return zero, false
	}

	return typed, true
}

func (c *cache[T]) Set(key string, value T, duration time.Duration) {
	c.cache.Set(c.buildKey(key), value, duration)
}

func (c *cache[T]) Delete(key string) {
	c.cache.Delete(c.buildKey(key))
}

func getUniqueInstance() *gocache.Cache {
	once.Do(func() {
		instance = gocache.New(tenMinutes, twentyMinutes)
	})

	return instance
}

func (c *cache[T]) buildKey(key string) string {
	var t T

	return fmt.Sprintf("%T:%s", t, key)
}
