---
name: formal-verify-ttl
description: Exhaustively checks the Memcached TTL promise of layer2-cache-connector, that a value stored with a positive ttl lives exactly that long, rounded up to a whole second, and a value stored with ttl 0 or less never expires. Covers memcached.expiration and the ttl argument of memcached.Client.Set. Use after any change to memcached/client.go or how a ttl is passed to Memcached, and before trusting a green unit test on expiry.
sync-commit: 9e27b12
---

# Formal check of the layer2-cache-connector Memcached TTL promise

## The promise and the harm

**Promise.** `Set(ctx, key, value, ttl)` on the Memcached driver with `ttl > 0` makes the value disappear when the ttl ends, rounded up to a whole second. With `ttl <= 0` the value never expires.

**Harm if broken.** A value that should expire lives forever, so users get stale sessions, tokens or prices. Or a value expires at once or early, so the cache never hits and the database takes the load. Neither shows up as an error.

`/verify-layer2-cache-connector` tests one 2 second ttl end to end. It never tries a ttl over 30 days, a sub-second ttl, or a ttl past the year 2038. This skill covers those.

## Tool and why

Plain `go test`, run on the real code through `go test -overlay`. `check` and `mutants` copy nothing into the repo and edit no product file. `fuzz` is the one exception: `go test -fuzz` needs the check file inside the package, so it copies `expiration_test.go` to `memcached/zz_formal_test.go` for the run and removes it on exit. A hard kill can leave that file behind, so delete it and never commit it.

- No formal verifier for Go is practical to install here. Gobra needs a separate Viper toolchain and annotations in the product code. A TLA+ model would be a hand-made copy of the code, and this promise is not about event order.
- So the check enumerates every case in a stated bound and compares the real code with a short independent spec. Inside the bound it covers every case. Outside it, it proves nothing.

## Run it

From the repo root:

```
.claude/skills/formal-verify-ttl/scripts/verify.sh check      # run on every change to a covered file
.claude/skills/formal-verify-ttl/scripts/verify.sh mutants    # proves the check can fail
.claude/skills/formal-verify-ttl/scripts/verify.sh fuzz 60s   # optional random search beyond the bound
.claude/skills/formal-verify-ttl/scripts/verify.sh drift      # which covered files changed since the sync commit
```

`check` prints `ok` for `memcached` when everything holds. Any other output is a failure. Read it as below.

## What is checked

**`memcached.expiration(ttl, now) int32`, in `memcached/client.go`.** The spec models what a memcached server does with the number: 0 is never, 1 to 2592000 (30 days) is seconds from now, anything bigger is a unix timestamp, and the value must fit an int32. For each case the check works out the moment memcached would drop the entry and compares it with `now + ceil(ttl)`.

- Rules checked: a ttl of 0 or less gives 0. A positive ttl never gives 0. The drop time equals `now + ceil(ttl)` exactly. A ttl so long that the timestamp would pass `MaxInt32` (19 Jan 2038) is cut to `MaxInt32`.
- Bound: every whole second from -5 to 3,000,000 (35 days), each with the extra amounts 0, 1 ns, 500 ms and 999,999,999 ns. That is repeated for seven clock values from 1970 to just before 2038. Plus +/-100 seconds around each switch point (30 days, the `MaxInt32` ceiling, 2^32, the largest ttl a Duration can hold), plus a coarse sweep up to the largest ttl, plus `MinInt64` and `MaxInt64`. About 84 million cases.
- Assumption: the clock is before 19 Jan 2038. See Known limits.

## Reading a result

- **A counterexample** names the ttl, the clock, and when memcached would drop the entry against when it should. Check it by hand, then fix `expiration` or, if the promise changed on purpose, change `problem` in `checks/memcached/expiration_test.go`.
- **A bug in the check itself** is a real possibility. Before changing product code, ask whether the spec in `problem` says what the doc says. Do not loosen the spec just to get a pass.
- `STALE`, `BROKEN` or `MISSED` from `mutants` mean the check no longer proves what it did. `STALE` means a covered line was reworded, so update the pattern in `scripts/verify.sh`. `MISSED` means a deliberate break got through, so the check has a hole.

## Coverage record

| Check | Code it describes |
| --- | --- |
| `checks/memcached/expiration_test.go` | `memcached/client.go`: `expiration`, `maxRelativeTTL`, and the ttl argument of `Client.Set` |

**sync-commit** (the line in the frontmatter) is the commit at which the check was confirmed to describe the covered file. `verify.sh drift` lists covered files that changed after it. When it lists any, re-read the changed code against the table above, update the check or the mutants if needed, run `check` and `mutants`, and only then move `sync-commit` forward to the current commit. Never move it first.

## Known limits

- **After 19 Jan 2038** the memcached ttl is a 32-bit number, so `expiration` returns `MaxInt32` for every ttl over 30 days, a time already in the past. Those entries would expire at once. The check assumes a clock before that date and does not test it. Nothing today is affected.
- **Not covered:** the redis and valkey drivers, memcached's own handling of the number, and clock differences between this machine and the memcached server (an absolute timestamp for a ttl over 30 days shifts by the difference).
- A pass is a pass inside the bounds above, not a proof for every input.
