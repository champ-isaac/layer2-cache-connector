# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Removed

- The root `layer2` package (`layer2.go`, `decorate.go`, `typed.go`). Every method body was `panic("not implemented")` and nothing called it: `Cache`, `New`, `NewRedis`, `NewMemcached`, `NewNamespace`, `NewTiered`, `NewTyped`, `JSONCodec`, `GetOrLoad` and `ErrUnsupported`. The module now has only the `redis`, `valkey`, `memcached` and `utils` packages. Namespacing, typed values, read-through loading and tiering can come back as a package when a consumer needs one.

### Changed

- `redis`, `valkey` and `memcached` reject, when the cache is opened and before any connection, every eviction policy for which layer1's `cache.EvictionPolicy.Local()` is true (`fifo`, `lru`, `clock`, `sieve`, `lfu`, `slru`, `2q`, `s3-fifo`, `arc`). The error names the policy and says only the `inmemory` backend supports it. This covers `redis.New` with `WithEvictionPolicy` and the DSN or config path. The `memcached` error for any other `eviction_policy` now names the policy too. `go.mod` now requires layer1 at `v0.0.0-20261202224921-eddadc754ca0` (`eddadc754ca0`).

### Added

- The Redis, Valkey and Memcached drivers and the shared `utils` package, as a Go module `github.com/champ-isaac/layer2-cache-connector` that requires Go 1.26.0 or newer. Added in `9e27b12`.
  - They were moved here from layer1-cache-connector, copied from its commit `d7dcd1d` with only the import paths changed. Layer1 now keeps the `cache` core, `inmemory` and `cachetest`, and layer2 imports it.
  - `redis` registers the schemes `redis` and `rediss`. `valkey` registers `valkey` and `valkeys` on the same client. `memcached` registers `memcached`. Registration goes through layer1's `cache.Register` and `cache.WithTLS`, so `cache.Open`, `cache.FromFile`, `cache.FromConfig` and `cache.FromEnv` find them once the package is imported.
  - `redis.Client` (go-redis v9) with options, `New`, `FromEnv`, `OptionsFromEnv`, `OptionsFromURL`, `Factory`, `NewCache` (which makes a `Client` a `cache.Cache`) and `Raw()` for the go-redis client. `memcached.Client` (gomemcache) is itself a `cache.Cache`, with `New`, `WithTimeout` and `WithMaxIdleConns`.
  - The behaviour is the one layer1 documented at `d7dcd1d`. A miss is `cache.ErrNotFound`, and deleting a missing key is not an error. A ttl of zero or less never expires. Memcached rounds a ttl up to whole seconds and clamps it at 19 January 2038. Redis and Valkey honour a context deadline.
  - Memory limits: `redis` and `valkey` apply `max_memory` and `eviction_policy` to the server with `CONFIG SET` at connect time, and return the server's `OOM command not allowed` as `cache.ErrOutOfMemory`. `memcached` returns an error when either is set.
  - `utils.HashRing`, a CRC-32 consistent-hash ring. The drivers do not use it.
  - Unit tests that need no Docker, and integration tests in each driver's `tests/` folder behind the `integration` build tag.
- `go.mod` depends on layer1 at `v0.0.0-20261202095530-33dcfdf74877`, which is the merge of layer1's pull request #53 (`33dcfdf74877`, after `d7dcd1d`). Layer1 has no tag yet. That change only moved the backends out of layer1 and kept the layer1 API these drivers use. Added in `89242e9`; `go.work` is git-ignored for local work against `../layer1-cache-connector`.
