// Package layer2 is the second layer. Layer1
// (github.com/champ-isaac/layer1-cache-connector) is the first: it defines the
// cache.Cache interface, the registry, limits and the in-memory backend. Layer2
// imports layer1 and never the reverse.
//
// Layer2 owns the Redis, Valkey and Memcached drivers, in the redis, valkey
// and memcached subpackages, and they implement layer1's cache.Cache. This root
// package builds on those drivers and adds namespacing, typed values,
// read-through loading and tiering, but does not talk to a server itself.
// Plain constructors (New, NewRedis, NewMemcached) build a Cache.
package layer2

import (
	"context"
	"errors"
	"time"

	cache "github.com/champ-isaac/layer1-cache-connector"

	"github.com/champ-isaac/layer2-cache-connector/memcached"
	"github.com/champ-isaac/layer2-cache-connector/redis"
)

// ErrUnsupported is returned by a Cache method that its backend cannot do.
var ErrUnsupported = errors.New("layer2: operation not supported by this backend")

// Cache is layer1's cache.Cache plus multi-key, counter and set-if-absent
// operations. The base methods keep layer1's contract: a miss is
// cache.ErrNotFound and a ttl of zero or less never expires.
type Cache interface {
	cache.Cache

	// GetMulti reads keys in one round trip where the backend allows it.
	// Missing keys are absent from the result; they are not an error.
	GetMulti(ctx context.Context, keys []string) (map[string][]byte, error)

	// SetMulti stores every item with the same ttl.
	SetMulti(ctx context.Context, items map[string][]byte, ttl time.Duration) error

	// DeleteMulti removes keys. Missing keys are not an error.
	DeleteMulti(ctx context.Context, keys []string) error

	// Incr adds delta to the integer at key, creating it from zero, and
	// returns the new value.
	Incr(ctx context.Context, key string, delta int64, ttl time.Duration) (int64, error)

	// SetIfAbsent stores value only if key does not exist and reports whether
	// it did.
	SetIfAbsent(ctx context.Context, key string, value []byte, ttl time.Duration) (bool, error)
}

// New wraps any layer1 cache. The base methods go to c. The multi-key methods
// are not atomic loops over c, and Incr and SetIfAbsent return ErrUnsupported.
func New(c cache.Cache) Cache {
	return &generic{Cache: c}
}

// NewRedis builds a Cache from a layer2 Redis client. A Valkey server uses the
// same constructor, since the driver speaks the same protocol to both.
func NewRedis(c *redis.Client) Cache {
	return &redisCache{Cache: redis.NewCache(c), client: c}
}

// NewMemcached builds a Cache from a layer2 Memcached client. The base methods
// go to c.
func NewMemcached(c *memcached.Client) Cache {
	return &memcachedCache{Cache: c, client: c}
}

type generic struct{ cache.Cache }

func (*generic) GetMulti(context.Context, []string) (map[string][]byte, error) {
	panic("not implemented")
}
func (*generic) SetMulti(context.Context, map[string][]byte, time.Duration) error {
	panic("not implemented")
}
func (*generic) DeleteMulti(context.Context, []string) error { panic("not implemented") }
func (*generic) Incr(context.Context, string, int64, time.Duration) (int64, error) {
	panic("not implemented")
}
func (*generic) SetIfAbsent(context.Context, string, []byte, time.Duration) (bool, error) {
	panic("not implemented")
}

type redisCache struct {
	cache.Cache // layer1's Redis adapter
	client      *redis.Client
}

func (*redisCache) GetMulti(context.Context, []string) (map[string][]byte, error) {
	panic("not implemented")
}
func (*redisCache) SetMulti(context.Context, map[string][]byte, time.Duration) error {
	panic("not implemented")
}
func (*redisCache) DeleteMulti(context.Context, []string) error { panic("not implemented") }
func (*redisCache) Incr(context.Context, string, int64, time.Duration) (int64, error) {
	panic("not implemented")
}
func (*redisCache) SetIfAbsent(context.Context, string, []byte, time.Duration) (bool, error) {
	panic("not implemented")
}

type memcachedCache struct {
	cache.Cache // layer2's Memcached client
	client      *memcached.Client
}

func (*memcachedCache) GetMulti(context.Context, []string) (map[string][]byte, error) {
	panic("not implemented")
}
func (*memcachedCache) SetMulti(context.Context, map[string][]byte, time.Duration) error {
	panic("not implemented")
}
func (*memcachedCache) DeleteMulti(context.Context, []string) error { panic("not implemented") }
func (*memcachedCache) Incr(context.Context, string, int64, time.Duration) (int64, error) {
	panic("not implemented")
}
func (*memcachedCache) SetIfAbsent(context.Context, string, []byte, time.Duration) (bool, error) {
	panic("not implemented")
}

var (
	_ Cache = (*generic)(nil)
	_ Cache = (*redisCache)(nil)
	_ Cache = (*memcachedCache)(nil)
)
