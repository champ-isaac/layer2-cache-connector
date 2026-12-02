# layer2-cache-connector

The **Redis**, **Valkey** and **Memcached** drivers for layer1's `cache.Cache` interface. Module `github.com/champ-isaac/layer2-cache-connector`, Go 1.26.0 or newer.

It is the second layer. [layer1-cache-connector](https://github.com/champ-isaac/layer1-cache-connector) holds `cache.Cache`, the registry, the errors, the limit types and `inmemory`. layer2 imports layer1, never the reverse.

## Packages

| Package | What it does |
|---|---|
| `redis` | Registers `redis` and `rediss` (TLS), on go-redis v9 |
| `valkey` | Registers `valkey` and `valkeys` (TLS), on the `redis` client |
| `memcached` | Registers `memcached`, on gomemcache |
| `utils` | `HashRing`, a consistent-hash ring. The drivers do not use it |

## Use

Each driver registers itself in `init`. Blank-import the ones you need, then open a cache through layer1:

```go
import (
    cache "github.com/champ-isaac/layer1-cache-connector"
    _ "github.com/champ-isaac/layer2-cache-connector/redis" // or valkey, memcached
)

c, err := cache.Open(ctx, "redis://:secret@127.0.0.1:6379/0")
defer c.Close()
err = c.Set(ctx, "user:42", []byte("ada"), time.Hour) // ttl 0 or less: no expiry
v, err := c.Get(ctx, "user:42")                       // a miss is cache.ErrNotFound
```

`cache.FromFile`, `cache.FromConfig` and `cache.FromEnv` work too, using layer1's `CACHE_*` variables.

### Without the registry

```go
rc, err := redis.New(ctx, redis.WithAddr("127.0.0.1:6379"), redis.WithPassword("secret"))
c := redis.NewCache(rc) // a cache.Cache. For Valkey, point New at it. rc.Raw() is go-redis
mc := memcached.New([]string{"127.0.0.1:11211"}, memcached.WithTimeout(200*time.Millisecond))
```

### DSNs

| Backend | DSN |
|---|---|
| Redis | `redis://[user]:[password]@host:6379/<db>`, optionally `?max_memory=256mb&eviction_policy=allkeys-lru` |
| Redis, TLS | `rediss://host:6379?ca_cert=/path/ca.pem&servername=redis.internal` |
| Valkey | `valkey://` and `valkeys://`, same format |
| Memcached | `memcached://host:11211?server=host2:11211&timeout=200ms&max_idle_conns=8` |

### Environment

With no host in the DSN, or with `redis.FromEnv`, the client reads `REDIS_ADDR`, `REDIS_USERNAME`, `REDIS_PASSWORD` and `REDIS_DB` (`VALKEY_*` for Valkey). Memcached reads `MEMCACHED_ADDRS`. Defaults are `127.0.0.1:6379` and `127.0.0.1:11211`.

## Memory limits and eviction

`max_memory` and `eviction_policy` come from layer1. The drivers take its eight Redis policies (`noeviction`, `allkeys-*`, `volatile-*`). Its other policies (`lru`, `arc`, and so on) run only in `inmemory`, and a driver rejects them at open.

- **Redis and Valkey:** with `max_memory`, `New` runs `CONFIG SET` once, at connect. That changes the **server** for every client until it restarts, and needs `CONFIG` permission, so a managed service may refuse. `OOM command not allowed` becomes `cache.ErrOutOfMemory`. Without a DSN, use `redis.WithMaxMemory` and `redis.WithEvictionPolicy`.
- **Memcached:** these are server start-up options (`-m`, `-M`). Setting either here is an error.

## Backend differences

- **Memcached** rounds a ttl up to whole seconds and clamps it at 19 January 2038. Keys are at most 250 bytes, with no spaces or control characters, and the server refuses the empty key. Only `timeout` bounds a call, not `ctx`. Redis and Valkey honour a `ctx` deadline.
- **Switching drivers is a data migration.** The new one starts empty, and Memcached can reject a key that Redis accepts.

## `utils.HashRing`

Not safe for concurrent use.

```go
ring := utils.New(100) // 100 virtual nodes
ring.Add("cache-a:11211")
node := ring.Get("user:42") // "" if the ring is empty
```

## Development

`go build ./... && go test ./...` needs no Docker. Integration tests need the servers from `docker compose up -d redis valkey memcached`:

```
go test -tags integration ./redis/tests ./valkey/tests ./memcached/tests
```

The Memcached tests flush the server and refuse one that holds items unless `MEMCACHED_TEST_FLUSH=1`.
