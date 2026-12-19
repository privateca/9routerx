// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"

	"9routerx/proxy/internal/db"
	internalproxy "9routerx/proxy/internal/proxy"
)

// maxProxyPoolsPerConnection bounds providerSpecificData.proxyPoolIds. The
// binding is a short ordered list an operator picks in the dashboard, not a
// feed: a hundred pools on one connection would only make every rotation step
// as slow as its slowest dead member.
const maxProxyPoolsPerConnection = 16

// multiPoolCachePrefix namespaces multi-pool clients in proxyClients. A
// multi-pool client is cached by its ordered id list, so it can never collide
// with a single-pool entry whose id happens to equal the first element.
const multiPoolCachePrefix = "multi\x00"

// multiPoolCursors holds one round-robin cursor per ordered pool list. Keyed by
// the list rather than by connection: two connections bound to the same set
// share the rotation, which spreads load evenly instead of giving each
// connection its own starting point.
var multiPoolCursors sync.Map // map[string]*atomic.Uint64

// poolSource is the slice of *db.Repo the dispatcher needs. The pool list is
// resolved per request, so a pool deleted or deactivated between requests
// drops out of the rotation without rebuilding the client.
type poolSource interface {
	GetProxyPool(poolID string) (*db.ProxyPool, error)
}

// proxyPoolIDsFromPSD reads the ordered multi-pool binding out of a
// providerSpecificData map, normalizing it the same way the dashboard
// validation does: trimmed, deduplicated, sentinels dropped, capped.
func proxyPoolIDsFromPSD(psd map[string]any) []string {
	if psd == nil {
		return nil
	}
	switch v := psd["proxyPoolIds"].(type) {
	case []string:
		return normalizeProxyPoolIDList(v)
	case []any:
		out := make([]string, 0, len(v))
		for _, e := range v {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return normalizeProxyPoolIDList(out)
	}
	return nil
}

// normalizeProxyPoolIDList trims, drops empty/sentinel entries and duplicates
// (first occurrence wins), and caps the list at maxProxyPoolsPerConnection.
func normalizeProxyPoolIDList(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, id := range in {
		id = strings.TrimSpace(id)
		if id == "" || id == "__none__" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
		if len(out) == maxProxyPoolsPerConnection {
			break
		}
	}
	return out
}

// poolDispatchTransport is the two-layer rotation: each request picks the next
// pool from the ordered binding, then that pool's own NextURL rotates inside
// it. Requests are delegated to a per-URL transport cached here, so the
// connection pooling (and the SSRF-guarded dialer) of every member is reused.
type poolDispatchTransport struct {
	ids     []string
	source  poolSource
	counter *atomic.Uint64
	// base is the connection's client transport, used as the base leg of a
	// relay pool (a relay is a RoundTripper over an ordinary client).
	base http.RoundTripper

	mu         sync.Mutex
	transports map[string]http.RoundTripper
}

// usablePools resolves the binding now: a pool that was deleted, deactivated
// or emptied since the client was cached simply drops out of this request's
// rotation.
func (t *poolDispatchTransport) usablePools() []*db.ProxyPool {
	if t.source == nil {
		return nil
	}
	pools := make([]*db.ProxyPool, 0, len(t.ids))
	for _, id := range t.ids {
		pool, err := t.source.GetProxyPool(id)
		if err != nil || pool == nil || !pool.IsActive {
			continue
		}
		if len(pool.UsableURLs()) == 0 {
			continue
		}
		pools = append(pools, pool)
	}
	return pools
}

// RoundTrip selects a pool, then a URL inside it, and delegates.
func (t *poolDispatchTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	pools := t.usablePools()
	if len(pools) == 0 {
		// Never fall back to a direct dial: the binding exists to keep the
		// request off the host's real IP, and a silent direct call would
		// publish it while the dashboard still shows the connection proxied.
		return nil, fmt.Errorf("proxy pools assigned (%d) but none usable", len(t.ids))
	}
	idx := t.counter.Add(1) - 1
	pool := pools[idx%uint64(len(pools))]
	proxyURLStr := pool.NextUsableURL()
	if proxyURLStr == "" {
		return nil, fmt.Errorf("proxy pool %q is assigned but carries no url", pool.ID)
	}
	logProxyOnce(pool.ID, proxyURLStr, pool.Type)
	resp, err := t.transportFor(pool, proxyURLStr).RoundTrip(req)
	if err != nil && pool.StrictProxy {
		// In a mixed binding the strict decision follows the pool this
		// request actually used: a lax member may fail open, a strict one
		// never may.
		return nil, fmt.Errorf("%w: proxy pool %q failed: %w", internalproxy.ErrStrictProxyRequired, pool.ID, err)
	}
	return resp, err
}

// transportFor returns (and caches) the transport for one pool URL. Relays get
// the relay RoundTripper over the connection's base transport; CONNECT proxies
// get the SSRF-guarded proxy transport.
func (t *poolDispatchTransport) transportFor(pool *db.ProxyPool, proxyURLStr string) http.RoundTripper {
	key := proxyURLStr
	if pool.IsEdgeRelay() {
		key = relayCachePrefix + proxyURLStr
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if rt := t.transports[key]; rt != nil {
		return rt
	}
	if len(t.transports) >= maxProxyClients {
		for victimKey, victim := range t.transports {
			if closer, ok := victim.(interface{ CloseIdleConnections() }); ok {
				closer.CloseIdleConnections()
			}
			delete(t.transports, victimKey)
			break
		}
	}
	var rt http.RoundTripper
	if pool.IsEdgeRelay() {
		rt = internalproxy.RelayTransport(proxyURLStr, t.base)
	} else {
		rt = internalproxy.NewSafeTransportForProxy(proxyURLStr)
	}
	t.transports[key] = rt
	return rt
}

// multiPoolClient returns the client for an ordered multi-pool binding,
// cached under the list's fingerprint. The client is marked no-direct-replay:
// a multi-pool binding is an assigned egress exactly like a single pool, so a
// proxy failure must surface instead of answering from the real IP.
func (h *ChatHandler) multiPoolClient(connData *ConnectionData, strictProxy bool) (*http.Client, error) {
	ids := connData.ProxyPoolIDs
	key := multiPoolCachePrefix + strings.Join(ids, "\x00")
	if strictProxy {
		key = strictCachePrefix + key
	}

	proxyClientsMu.RLock()
	client, ok := proxyClients[key]
	proxyClientsMu.RUnlock()
	if ok {
		connData.ResolvedProxyPool = fmt.Sprintf("%d pools", len(ids))
		return client, nil
	}

	proxyClientsMu.Lock()
	defer proxyClientsMu.Unlock()
	if client, ok = proxyClients[key]; ok {
		connData.ResolvedProxyPool = fmt.Sprintf("%d pools", len(ids))
		return client, nil
	}

	counter, _ := multiPoolCursors.LoadOrStore(key, new(atomic.Uint64))
	base := http.DefaultTransport
	timeout := http.Client{}.Timeout
	if h.Client != nil {
		timeout = h.Client.Timeout
		if h.Client.Transport != nil {
			base = h.Client.Transport
		}
	}
	tr := &poolDispatchTransport{
		ids:        ids,
		source:     h.Repo,
		counter:    counter.(*atomic.Uint64),
		base:       base,
		transports: make(map[string]http.RoundTripper),
	}
	if len(tr.usablePools()) == 0 {
		return nil, fmt.Errorf("proxy pools assigned (%d) but none usable", len(ids))
	}
	if len(proxyClients) >= maxProxyClients {
		for victimKey, victim := range proxyClients {
			victim.CloseIdleConnections()
			delete(proxyClients, victimKey)
			break
		}
	}
	client = internalproxy.ForbidDirectReplay(&http.Client{Transport: tr, Timeout: timeout})
	proxyClients[key] = client
	connData.ResolvedProxyPool = fmt.Sprintf("%d pools", len(ids))
	return client, nil
}
