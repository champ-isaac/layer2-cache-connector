package redis

import (
	"net"
	"sync/atomic"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cache "github.com/champ-isaac/layer1-cache-connector"
)

// idleServer listens on a loopback port and counts the connections made to it.
// A cache that is rejected before it connects must leave the count at zero.
func idleServer(t *testing.T) (addr string, accepted *atomic.Int32) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	accepted = new(atomic.Int32)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			accepted.Add(1)
			_ = c.Close()
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return ln.Addr().String(), accepted
}

func localPolicies(t *testing.T) []cache.EvictionPolicy {
	t.Helper()
	var local []cache.EvictionPolicy
	for _, p := range cache.EvictionPolicies() {
		if p.Local() {
			local = append(local, p)
		}
	}
	for _, want := range []cache.EvictionPolicy{cache.FIFO, cache.LRU, cache.Clock, cache.Sieve, cache.LFU, cache.SLRU, cache.TwoQ, cache.S3FIFO, cache.ARC} {
		require.Contains(t, local, want, "layer1 no longer reports %q as a local policy", want)
	}
	return local
}

// Every open path ends in New, so one rejection point covers them all.
func TestRedisRejectsLocalPolicyBeforeConnecting(t *testing.T) {
	for _, p := range localPolicies(t) {
		for name, open := range map[string]func(addr string) error{
			"WithEvictionPolicy": func(addr string) error {
				_, err := New(ctx, WithAddr(addr), WithMaxMemory(1<<20), WithEvictionPolicy(p))
				return err
			},
			"WithEvictionPolicy without a limit": func(addr string) error {
				_, err := New(ctx, WithAddr(addr), WithEvictionPolicy(p))
				return err
			},
			"DSN with a limit": func(addr string) error {
				_, err := cache.Open(ctx, "redis://"+addr+"?max_memory=1mb&eviction_policy="+string(p))
				return err
			},
			"DSN without a limit": func(addr string) error {
				_, err := cache.Open(ctx, "redis://"+addr+"?eviction_policy="+string(p))
				return err
			},
			"config": func(addr string) error {
				_, err := cache.FromConfig(ctx, cache.Config{URL: "redis://" + addr, EvictionPolicy: string(p)})
				return err
			},
		} {
			addr, accepted := idleServer(t)
			err := open(addr)
			require.Error(t, err, "redis, policy %q, %s: open succeeded", p, name)
			assert.ErrorContains(t, err, `"`+string(p)+`"`, "redis, policy %q, %s: the error must name the policy", p, name)
			assert.ErrorContains(t, err, "only supported by the inmemory backend", "redis, policy %q, %s", p, name)
			assert.Zero(t, accepted.Load(), "redis, policy %q, %s: a connection was made", p, name)
		}
	}
}

// Walks every name layer1 knows, so a policy added there cannot slip through.
func TestRedisRejectsExactlyTheLocalPolicies(t *testing.T) {
	require.NotEmpty(t, cache.EvictionPolicies())
	for _, p := range cache.EvictionPolicies() {
		mr := miniredis.RunT(t)
		c, err := cache.Open(ctx, "redis://"+mr.Addr()+"?eviction_policy="+string(p))
		if p.Local() {
			assert.Error(t, err, "redis must reject the local policy %q", p)
			continue
		}
		if assert.NoError(t, err, "redis must accept the server policy %q", p) {
			require.NoError(t, c.Close())
		}
	}
}
