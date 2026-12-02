# layer2-cache-connector verification map

The maintained source for verifying what a consumer of the layer2 Redis, Valkey and Memcached drivers sees. Read this index, then the matching feature file.

## Baseline preconditions

- Run from the repo root with Docker running.
- `verify.sh up` has started `redis` (127.0.0.1:6381), `valkey` (127.0.0.1:6380) and `memcached` (127.0.0.1:11211) from `docker-compose.yaml`.
- `verify.sh doctor` passes for all three backends.
- Never flush a server. Use only keys with the prefix `verify-<run-id>:`.

## Driving conventions

- Use only the public API: layer1's `cache.FromFile`, `Open`, `Backends`, `Config.DriverName` and the `Cache` methods. The layer2 packages are blank-imported so they register.
- Open each backend from a YAML config file, the way a deployed program would.
- Compare errors with `errors.Is(err, cache.ErrNotFound)`, never by message. The exception is the registry section, which checks that a bad DSN gives an error naming the problem and never the password.

## Proof and skip reporting

- Each check prints the value or error the caller received.
- Keep `transcript.txt` and the `<backend>.yaml` files in the run's evidence directory.
- If a backend cannot be reached, report the failing `doctor` line. Do not count the backend as verified through another one.

## Features

- [Get, Set and Delete](./get-set-delete.md) covers the core read/write/remove paths on all three backends.
- [Expiry (TTL)](./ttl.md) covers entries that expire and entries that do not.
- [Driver registration and DSNs](./registry.md) covers the schemes the drivers register and the errors for a bad DSN.
- [Backend differences](./backend-differences.md) covers the documented places where memcached differs from redis and valkey.
