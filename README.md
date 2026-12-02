# layer2-cache-connector

layer2-cache-connector is a Go module with the **Redis**, **Valkey** and **Memcached** drivers for layer1's `cache.Cache` interface, plus a small shared `utils` package.

It is the second layer. The first layer is [layer1-cache-connector](https://github.com/champ-isaac/layer1-cache-connector) (`github.com/champ-isaac/layer1-cache-connector`). **layer1 holds `cache.Cache`, `cache.ErrNotFound`, `cache.ErrOutOfMemory`, the driver registry, the memory-limit and eviction-policy types, the JSON helpers, the `inmemory` backend and the `cachetest` contract suite.** layer2 imports layer1 and layer1 never imports layer2. This module has no copy of any of those.

- Module path: `github.com/champ-isaac/layer2-cache-connector`
- Requires **Go 1.26.0** or newer.
- layer1 is pinned at `v0.0.0-20261202095530-33dcfdf74877` (layer1 has no tag yet).

## Packages

| Package | Import path | What it does |
|---|---|---|
| `redis` | `github.com/champ-isaac/layer2-cache-connector/redis` | Registers the schemes `redis` and `rediss` (TLS). Also `redis.Client`, built on go-redis v9, with options, `FromEnv` and `OptionsFromEnv` |
| `valkey` | `github.com/champ-isaac/layer2-cache-connector/valkey` | Registers `valkey` and `valkeys` (TLS). Valkey speaks the Redis protocol, so it reuses the `redis` client |
| `memcached` | `github.com/champ-isaac/layer2-cache-connector/memcached` | Registers `memcached`. `memcached.Client` is built on gomemcache and is itself a `cache.Cache` |
| `utils` | `github.com/champ-isaac/layer2-cache-connector/utils` | `HashRing`, a consistent-hash ring. None of the drivers use it |

## Use

Each driver registers itself in `init` with layer1's registry, like a `database/sql` driver. Import the ones you need with a blank import, then open a cache through layer1:

```go
import (
    "context"
    "errors"
    "fmt"
    "time"

    cache "github.com/champ-isaac/layer1-cache-connector"

    _ "github.com/champ-isaac/layer2-cache-connector/memcached"
    _ "github.com/champ-isaac/layer2-cache-connector/redis"
    _ "github.com/champ-isaac/layer2-cache-connector/valkey"
)

ctx := context.Background()
c, err := cache.Open(ctx, "redis://:secret@127.0.0.1:6379/0")
if err != nil { return err }
defer c.Close()

err = c.Set(ctx, "user:42", []byte("ada"), time.Hour) // ttl 0 or less means no expiry
v, err := c.Get(ctx, "user:42")
if errors.Is(err, cache.ErrNotFound) { /* a miss */ }
fmt.Println(string(v)) // ada
```

`cache.FromFile`, `cache.FromConfig` and `cache.FromEnv` also work once the driver is imported. Their config file format and the `CACHE_BACKEND`, `CACHE_URL`, `CACHE_MAX_MEMORY` and `CACHE_EVICTION_POLICY` variables are defined by layer1. If you ask for a scheme whose package you did not import, layer1 reports it as unknown.

To store a struct, map or slice, use layer1's `cache.SetJSON` and `cache.GetJSON` with any of these drivers.

### Without the registry

Each package can also be used directly:

```go
import (
    "github.com/champ-isaac/layer2-cache-connector/memcached"
    "github.com/champ-isaac/layer2-cache-connector/redis"
)

// Redis or Valkey: a Client, and an adapter that makes it a cache.Cache.
rc, err := redis.New(ctx, redis.WithAddr("127.0.0.1:6379"), redis.WithPassword("secret"))
if err != nil { return err }
var c cache.Cache = redis.NewCache(rc)

// Memcached: the client already is a cache.Cache.
mc := memcached.New([]string{"127.0.0.1:11211"}, memcached.WithTimeout(200*time.Millisecond))
```

For Valkey, use the same `redis.New` and point it at the Valkey server. `redis.Client.Raw()` returns the go-redis client for transactions and any other command, and `redis.Client` also has hash, set, pipeline and scan helpers.

### DSNs

| Backend | DSN |
|---|---|
| Redis | `redis://[user]:[password]@host:6379/<db>`, optionally with `?max_memory=256mb&eviction_policy=allkeys-lru` |
| Redis with TLS | `rediss://host:6379?ca_cert=/path/ca.pem&servername=redis.internal` (`servername` defaults to the host) |
| Valkey | `valkey://...` and `valkeys://...`, same format as Redis |
| Memcached | `memcached://host:11211?server=host2:11211&timeout=200ms&max_idle_conns=8` |

An error from `cache.Open` never contains the DSN, because it can hold a password.

### Environment

With no host in the DSN, or when you call `redis.FromEnv`, the client reads these variables. `CACHE_BACKEND` and `CACHE_URL` choose the driver and belong to layer1.

| Variable | Meaning | Default |
|---|---|---|
| `REDIS_ADDR`, `REDIS_USERNAME`, `REDIS_PASSWORD`, `REDIS_DB` | Redis settings. `VALKEY_*` for Valkey | `127.0.0.1:6379`, empty, empty, `0` |
| `MEMCACHED_ADDRS` | comma separated `host:port` list | `127.0.0.1:11211` |

Pool size, timeouts and TLS are not read from the environment. Use a DSN or the options `redis.WithPoolSize`, `WithReadTimeout`, `WithWriteTimeout`, `WithEnableTLS`, `WithCACertPath` and `WithServerName`.

## Memory limits and eviction

The settings and the eight policy names come from layer1 (`cache.EvictionPolicy`: `noeviction`, `allkeys-lru`, `allkeys-lfu`, `allkeys-random`, `volatile-lru`, `volatile-lfu`, `volatile-random`, `volatile-ttl`). What these drivers do with them:

| Backend | Limit and policy |
|---|---|
| `redis`, `valkey` | The server owns memory and eviction. When `max_memory` is set, the client sends `CONFIG SET maxmemory-policy` and then `CONFIG SET maxmemory` once, at connect time. This changes the **server**, for every client of it, until it restarts. It needs permission to run `CONFIG`, so managed services often refuse, and then opening the cache fails. With no `max_memory`, nothing is sent. The server's `OOM command not allowed` reply is returned as `cache.ErrOutOfMemory`. The options for code without a DSN are `redis.WithMaxMemory` and `redis.WithEvictionPolicy` |
| `memcached` | Not available from the client. Memory and eviction are server start-up options (`-m`, and `-M` to refuse writes when full). Setting `max_memory` or `eviction_policy` is an error, not a silent no-op |

## Backend differences

- **Memcached** counts TTL in whole seconds, so a ttl is rounded up. Its expiry is a 32-bit Unix time, so a ttl that would end after 19 January 2038 is clamped to that moment. Keys are at most 250 bytes with no spaces or control characters (`memcache.ErrMalformedKey`), and the server refuses the empty key. The client has no context support: `ctx` is checked before each call, so a deadline that passes during a call does not cut it short. The `timeout` setting bounds a call.
- **Redis and Valkey** honour a call's context deadline. A call stuck on a silent server returns an error that wraps `context.DeadlineExceeded`.
- **Switching drivers is a data migration, not a toggle.** A new driver starts empty, replicas on different drivers do not share deletes, and Memcached can reject a key that Redis accepts, at the first `Set` and not at start-up. Try it in staging.

## `utils.HashRing`

A consistent-hash ring over node names, using CRC-32 and virtual nodes. It is not used by the drivers and is not safe for concurrent use.

```go
ring := utils.New(100) // 100 virtual nodes per node
ring.Add("cache-a:11211")
ring.Add("cache-b:11211")
node := ring.Get("user:42") // "" if the ring is empty
```

## Development

Unit tests need no Docker. Redis and Valkey run against miniredis, and Memcached against an in-process fake server:

```
go build ./... && go test ./...
```

The integration tests are in each driver's `tests/` folder, behind the `integration` build tag. They need a real server:

```
go test -tags integration ./redis/tests       # 127.0.0.1:6381
go test -tags integration ./valkey/tests      # 127.0.0.1:6380, password "user", database 1
go test -tags integration ./memcached/tests   # 127.0.0.1:11211
```

The Memcached tests flush the whole server, so they refuse to run if it already holds items, unless `MEMCACHED_TEST_FLUSH=1` is set. Run them only against a throwaway server. A Docker compose file for these three servers is not committed to this repository yet.

For local work against a checkout of layer1, add a `go.work` that uses `../layer1-cache-connector`. `go.work` is git-ignored. CI and `go.mod` use the pinned layer1 version.
