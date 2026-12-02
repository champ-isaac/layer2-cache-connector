package layer2

import (
	"context"
	"time"

	cache "github.com/champ-isaac/layer1-cache-connector"
)

// NewNamespace returns a Cache that prefixes every key with prefix before it
// reaches c. Close closes c.
func NewNamespace(c Cache, prefix string) Cache {
	return &namespaced{c: c, prefix: prefix}
}

// TieredOptions tunes NewTiered.
type TieredOptions struct {
	// NearTTL caps how long a value read from far stays in near. Zero or less
	// means the value's own remaining ttl is not capped.
	NearTTL time.Duration
	// WriteThrough also writes to near on Set. Otherwise Set writes far only
	// and drops the key from near.
	WriteThrough bool
}

// NewTiered returns a Cache that reads near first and falls back to far, then
// fills near. near is typically layer1's in-memory cache. Nothing tells other
// replicas when a key changes, so near entries only leave by expiry.
// Close closes both tiers.
func NewTiered(near cache.Cache, far Cache, o TieredOptions) Cache {
	return &tiered{near: near, far: far, opts: o}
}

type namespaced struct {
	c      Cache
	prefix string
}

func (*namespaced) Get(context.Context, string) ([]byte, error) { panic("not implemented") }
func (*namespaced) Set(context.Context, string, []byte, time.Duration) error {
	panic("not implemented")
}
func (*namespaced) Delete(context.Context, string) error { panic("not implemented") }
func (*namespaced) Ping(context.Context) error           { panic("not implemented") }
func (*namespaced) Close() error                         { panic("not implemented") }
func (*namespaced) GetMulti(context.Context, []string) (map[string][]byte, error) {
	panic("not implemented")
}
func (*namespaced) SetMulti(context.Context, map[string][]byte, time.Duration) error {
	panic("not implemented")
}
func (*namespaced) DeleteMulti(context.Context, []string) error { panic("not implemented") }
func (*namespaced) Incr(context.Context, string, int64, time.Duration) (int64, error) {
	panic("not implemented")
}
func (*namespaced) SetIfAbsent(context.Context, string, []byte, time.Duration) (bool, error) {
	panic("not implemented")
}

type tiered struct {
	near cache.Cache
	far  Cache
	opts TieredOptions
}

func (*tiered) Get(context.Context, string) ([]byte, error) { panic("not implemented") }
func (*tiered) Set(context.Context, string, []byte, time.Duration) error {
	panic("not implemented")
}
func (*tiered) Delete(context.Context, string) error { panic("not implemented") }
func (*tiered) Ping(context.Context) error           { panic("not implemented") }
func (*tiered) Close() error                         { panic("not implemented") }
func (*tiered) GetMulti(context.Context, []string) (map[string][]byte, error) {
	panic("not implemented")
}
func (*tiered) SetMulti(context.Context, map[string][]byte, time.Duration) error {
	panic("not implemented")
}
func (*tiered) DeleteMulti(context.Context, []string) error { panic("not implemented") }
func (*tiered) Incr(context.Context, string, int64, time.Duration) (int64, error) {
	panic("not implemented")
}
func (*tiered) SetIfAbsent(context.Context, string, []byte, time.Duration) (bool, error) {
	panic("not implemented")
}

var (
	_ Cache = (*namespaced)(nil)
	_ Cache = (*tiered)(nil)
)
