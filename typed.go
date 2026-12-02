package layer2

import (
	"context"
	"time"

	cache "github.com/champ-isaac/layer1-cache-connector"
)

// Codec turns a T into bytes and back.
type Codec[T any] interface {
	Marshal(T) ([]byte, error)
	Unmarshal([]byte) (T, error)
}

// JSONCodec returns a Codec that uses encoding/json.
func JSONCodec[T any]() Codec[T] { return jsonCodec[T]{} }

type jsonCodec[T any] struct{}

func (jsonCodec[T]) Marshal(T) ([]byte, error)   { panic("not implemented") }
func (jsonCodec[T]) Unmarshal([]byte) (T, error) { panic("not implemented") }

// Loader produces the value for key when the cache has none.
//
// GetOrLoad returns a Loader's error exactly as the Loader returned it. It is
// not wrapped, so errors.Is and errors.As work on it directly.
type Loader[T any] func(ctx context.Context, key string) (T, error)

// LoadOptions tunes GetOrLoad.
type LoadOptions struct {
	// TTL is the ttl for a loaded value. Zero or less never expires, as in
	// layer1.
	TTL time.Duration
	// NegativeTTL, when positive, caches a loader's cache.ErrNotFound for that
	// long so repeated misses skip the loader. Zero means do not cache misses.
	NegativeTTL time.Duration
	// Jitter spreads TTL by up to this fraction (0 to 1) to avoid values
	// expiring together.
	Jitter float64
}

// Typed reads and writes values of type T through a cache.Cache using a Codec.
type Typed[T any] struct {
	c     cache.Cache
	codec Codec[T]
	// in-flight load tracking for GetOrLoad is added with the implementation.
}

// NewTyped returns a Typed that stores values in c encoded by codec.
func NewTyped[T any](c cache.Cache, codec Codec[T]) *Typed[T] {
	return &Typed[T]{c: c, codec: codec}
}

// Get reads key. A miss is cache.ErrNotFound. Bytes that codec cannot decode
// return its error and the zero T.
func (*Typed[T]) Get(ctx context.Context, key string) (T, error) { panic("not implemented") }

// Set encodes v and stores it under key with ttl.
func (*Typed[T]) Set(ctx context.Context, key string, v T, ttl time.Duration) error {
	panic("not implemented")
}

// Delete removes key. A missing key is not an error.
func (*Typed[T]) Delete(ctx context.Context, key string) error { panic("not implemented") }

// GetOrLoad returns the cached value for key. On a miss it calls load once for
// all concurrent callers of the same key, stores the result with o, and returns
// it. A load error is returned unwrapped and nothing is stored.
func (*Typed[T]) GetOrLoad(ctx context.Context, key string, load Loader[T], o LoadOptions) (T, error) {
	panic("not implemented")
}
