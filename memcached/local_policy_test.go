package memcached

import (
	"net"
	"sync/atomic"
	"testing"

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

func TestMemcachedRejectsLocalPolicyBeforeConnecting(t *testing.T) {
	for _, p := range localPolicies(t) {
		for name, open := range map[string]func(addr string) error{
			"DSN": func(addr string) error {
				_, err := cache.Open(ctx, "memcached://"+addr+"?eviction_policy="+string(p))
				return err
			},
			"DSN with a limit": func(addr string) error {
				_, err := cache.Open(ctx, "memcached://"+addr+"?max_memory=64mb&eviction_policy="+string(p))
				return err
			},
			"config": func(addr string) error {
				_, err := cache.FromConfig(ctx, cache.Config{URL: "memcached://" + addr, EvictionPolicy: string(p)})
				return err
			},
		} {
			addr, accepted := idleServer(t)
			err := open(addr)
			require.Error(t, err, "memcached, policy %q, %s: open succeeded", p, name)
			assert.ErrorContains(t, err, `"`+string(p)+`"`, "memcached, policy %q, %s: the error must name the policy", p, name)
			assert.ErrorContains(t, err, "only supported by the inmemory backend", "memcached, policy %q, %s", p, name)
			assert.Zero(t, accepted.Load(), "memcached, policy %q, %s: a connection was made", p, name)
		}
	}
}

// Memcached has no policy a client can set, so it rejects every name layer1
// knows. A local one gets the inmemory wording, any other names the policy.
func TestMemcachedRejectsEveryPolicy(t *testing.T) {
	require.NotEmpty(t, cache.EvictionPolicies())
	for _, p := range cache.EvictionPolicies() {
		addr, accepted := idleServer(t)
		_, err := cache.Open(ctx, "memcached://"+addr+"?eviction_policy="+string(p))
		require.Error(t, err, "memcached must reject the policy %q", p)
		assert.ErrorContains(t, err, `"`+string(p)+`"`, "memcached, policy %q: the error must name the policy", p)
		if p.Local() {
			assert.ErrorContains(t, err, "only supported by the inmemory backend", "memcached, policy %q", p)
		} else {
			assert.ErrorContains(t, err, "cannot be set from the client", "memcached, policy %q", p)
		}
		assert.Zero(t, accepted.Load(), "memcached, policy %q: a connection was made", p)
	}
}
