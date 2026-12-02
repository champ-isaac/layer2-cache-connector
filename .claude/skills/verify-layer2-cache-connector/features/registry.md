# Driver registration and DSNs

Each driver package registers its schemes with layer1's registry in `init`. A program imports the packages it needs, then opens a backend by DSN or config file.

## Sub-features

- `reg-list` `cache.Backends()` lists exactly `memcached, redis, rediss, valkey, valkeys` when only the three layer2 packages are imported.
- `reg-memcached-timeout` A memcached DSN with `timeout=soon` is an error that says `bad timeout`.
- `reg-memcached-limits` A memcached DSN with `max_memory` is an error that names `max_memory`, not a silent no-op.
- `reg-redis-db` A redis DSN with a non-numeric database is an error that says `bad database`.
- `reg-no-password` An open that fails does not put the DSN password in its error.

## How to get to it (user POV)

- `cache.Open(ctx, dsn)` and `cache.FromFile(ctx, "cache.yaml")` after the blank imports of `.../redis`, `.../valkey` and `.../memcached`.

## Driving it with verify.sh

Preconditions: baseline from the README.

- **Registry section.** `verify.sh drive`. The `registry` section of the transcript shows five `[PASS]` lines, each with the list or error the caller got.
- **Config files.** Each `<backend>.yaml` in the evidence directory is the file the backend was opened from.

## Gotchas

- `redis` and `valkey` also register `rediss` and `valkeys` (TLS). The driver does not open those, since compose has no TLS server.
- The driver never sets `max_memory` on redis or valkey, because the driver would `CONFIG SET` the shared server. That path is covered by the unit tests only.
- Environment lookup (`REDIS_ADDR`, `VALKEY_ADDR`, `MEMCACHED_ADDRS`) is not covered. Add a journey if it changes.
