// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"context"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"9routerx/proxy/internal/db"
	"9routerx/proxy/internal/handlerutil"
	"9routerx/proxy/internal/providers"
)

// countProxyPoolBindings counts, per pool, what still points at it. A pool is
// in use by a connection that pins it, by a provider strategy that pins it, or
// by any provider rotating across the active pools — the last case covers every
// pool rotation would pick, so none of them can be deleted underneath it.
func (h *DashboardHandler) countProxyPoolBindings() map[string]int {
	boundCounts := make(map[string]int)
	conns, _ := h.Repo.GetProviderConnections("", false)
	for _, c := range conns {
		if c == nil {
			continue
		}
		var dataMap map[string]any
		if c.Data != "" {
			_ = json.Unmarshal([]byte(c.Data), &dataMap)
		}
		poolID := handlerutil.GetString(dataMap, "proxyPoolId")
		if poolID == "" {
			if psd, ok := dataMap["providerSpecificData"].(map[string]any); ok {
				poolID = handlerutil.GetString(psd, "proxyPoolId")
			}
		}
		if poolID != "" {
			boundCounts[poolID]++
		}
	}
	if h.Repo == nil {
		return boundCounts
	}
	settings, err := h.Repo.GetSettings()
	if err != nil || settings == nil {
		return boundCounts
	}
	rotating := false
	for provider, strat := range settings.ProviderStrategies {
		// Same gate the chat path applies: only a NoAuth provider's
		// `rotateStrategy` means pool rotation, so counting rotation usage for
		// a keyed provider would refuse deletion of pools nobody rotates over.
		if db.IsProxyPoolRotation(strat.ProxyRotateStrategy) && providers.IsNoAuthProvider(provider) {
			rotating = true
		}
		if strat.ProxyPoolID != "" && strat.ProxyPoolID != "__none__" {
			boundCounts[strat.ProxyPoolID]++
		}
	}
	if rotating {
		// Rotation draws from every active pool, so each one counts as in use —
		// but only when nothing else already counts it. A pinned pool must not
		// read as two bindings, and a provider rotating over the pool it also
		// pins is still one binding.
		for _, id := range h.Repo.ActivePoolIDs() {
			if boundCounts[id] == 0 {
				boundCounts[id] = 1
			}
		}
	}
	return boundCounts
}

// HandleGetProxyPools handles GET /api/proxy-pools.
func (h *DashboardHandler) HandleGetProxyPools(w http.ResponseWriter, r *http.Request) {
	includeUsage := r.URL.Query().Get("includeUsage") == "true"
	pools, err := h.Repo.ListProxyPools()
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if includeUsage {
		boundCounts := h.countProxyPoolBindings()

		for _, p := range pools {
			if id, ok := p["id"].(string); ok {
				p["boundConnectionCount"] = boundCounts[id]
			}
		}
	}

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"proxyPools": pools,
	})
}

// validateProxyURL rejects pool URLs a Go http.Client could never dial: the
// scheme must be one the transport can proxy through (http, https, socks5,
// socks5h) and the host must be present. url.Parse alone is not enough — it
// happily accepts "not-a-url" as a relative path with an empty host, which
// used to persist as an unusable pool. socks5 used to be rejected here even
// though the pool type and the transport both support it, which made a SOCKS5
// pool impossible to create through the API at all.
func validateProxyURL(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("proxy URL is not parseable: %w", err)
	}
	switch parsed.Scheme {
	case "http", "https", "socks5", "socks5h":
	default:
		return fmt.Errorf("proxy URL scheme must be http, https, socks5 or socks5h, got %q", parsed.Scheme)
	}
	if parsed.Host == "" {
		return fmt.Errorf("proxy URL is missing a host")
	}
	return nil
}

// HandleCreateProxyPool handles POST /api/proxy-pools.
func (h *DashboardHandler) HandleCreateProxyPool(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	defer func() { _ = r.Body.Close() }()

	var req struct {
		Name        string   `json:"name"`
		ProxyURL    string   `json:"proxyUrl"`
		URLs        []string `json:"urls"`
		Type        string   `json:"type"`
		NoProxy     string   `json:"noProxy"`
		StrictProxy bool     `json:"strictProxy"`
		IsActive    *bool    `json:"isActive"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if req.Name == "" {
		req.Name = "Proxy Pool"
	}
	if req.Type == "" {
		if strings.HasPrefix(req.ProxyURL, "socks") {
			req.Type = "socks5"
		} else {
			req.Type = "http"
		}
	}

	if err := validateProxyURL(req.ProxyURL); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	poolData := db.ProxyPoolData{
		Name:        req.Name,
		ProxyURL:    req.ProxyURL,
		NoProxy:     req.NoProxy,
		Type:        req.Type,
		StrictProxy: req.StrictProxy,
	}

	// An absent isActive keeps the historical create default (active); only
	// an explicit false — the form's Active switch flipped off — starts the
	// pool inactive.
	createActive := req.IsActive == nil || *req.IsActive
	created, err := h.Repo.InsertProxyPool(poolData, createActive)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	handlerutil.WriteJSON(w, http.StatusOK, created)
}

// HandleUpdateProxyPool handles PUT /api/proxy-pools/{id}.
func (h *DashboardHandler) HandleUpdateProxyPool(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing proxy pool id")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	defer func() { _ = r.Body.Close() }()

	var updates map[string]any
	if err := json.Unmarshal(body, &updates); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if rawURL, ok := updates["proxyUrl"].(string); ok {
		if err := validateProxyURL(rawURL); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	if err := h.Repo.UpdateProxyPool(id, updates); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
}

// HandleDeleteProxyPool handles DELETE /api/proxy-pools/{id}.
// Upstream parity: refuse with 409 while connections are still bound to the pool.
func (h *DashboardHandler) HandleDeleteProxyPool(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing proxy pool id")
		return
	}

	if bound := h.countProxyPoolBindings()[id]; bound > 0 {
		handlerutil.WriteJSON(w, http.StatusConflict, map[string]any{
			"error":                "Proxy pool is currently in use",
			"boundConnectionCount": bound,
		})
		return
	}

	if err := h.Repo.DeleteProxyPool(id); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
}

// HandleTestProxyPool handles POST /api/proxy-pools/{id}/test.
//
// The check dials every usable member URL of the pool, not one sampled entry:
// a pool is only as healthy as the members rotation actually picks from, and
// probing a single URL made the verdict a coin flip on a multi-URL pool (one
// dead member marked a live pool failed, one live member marked a pool of dead
// entries passed). The pool passes when at least one member answers and fails
// only when every member does; the reported latency is the fastest alive
// member's, the path a request would take.
func (h *DashboardHandler) HandleTestProxyPool(w http.ResponseWriter, r *http.Request) {
	id := getURLParam(r, "id")
	if id == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing proxy pool id")
		return
	}

	pool, err := h.Repo.GetProxyPool(id)
	if err != nil || pool == nil {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "proxy pool not found")
		return
	}

	urls := pool.UsableURLs()
	if len(urls) == 0 {
		msg := "no proxy URLs configured"
		if len(pool.URLs) > 0 {
			msg = "no usable proxy URLs configured"
		}
		h.writeProbeResult(w, id, false, 0, msg)
		return
	}

	res := h.probePoolURLs(r.Context(), pool, urls)
	// A caller that went away mid-check (tab closed, navigation) is an aborted
	// measurement, not a verdict about the pool: persisting it would mark the
	// pool failed and take it out of rotation because the browser cancelled the
	// request. The inner probe deadline does not cancel r.Context, so this only
	// trips on a real client abort.
	if r.Context().Err() != nil {
		return
	}
	h.writePoolProbeResult(w, id, res)
}

// poolProbeWorkers bounds how many member URLs of one pool are dialed at once.
// A harvest pool can hold hundreds of URLs; eight keeps one dashboard test
// bounded without stampeding the operator's egress IP (the harvester's width).
const poolProbeWorkers = 8

// poolProbeDeadline bounds one pool test end to end. Healthy members answer
// well under a second, and a pool whose members all time out would otherwise
// hold the request for minutes on hundreds of entries; members not reached by
// the deadline count as failed.
const poolProbeDeadline = 20 * time.Second

// poolProbeResult aggregates one pool test across its member URLs.
type poolProbeResult struct {
	OK      bool
	Alive   int
	Total   int
	Latency int64
	Err     string
}

// probePoolURLs probes every given member URL concurrently and folds the
// outcomes into one verdict. A deadline expiry makes the remaining probes
// return immediately with the context error, so the aggregation stays bounded.
func (h *DashboardHandler) probePoolURLs(ctx context.Context, pool *db.ProxyPool, urls []string) poolProbeResult {
	res := poolProbeResult{Total: len(urls)}

	type outcome struct {
		ok      bool
		latency int64
		errStr  string
	}
	outcomes := make([]outcome, len(urls))

	ctx, cancel := context.WithTimeout(ctx, poolProbeDeadline)
	defer cancel()

	jobs := make(chan int)
	var wg sync.WaitGroup
	workers := poolProbeWorkers
	if workers > len(urls) {
		workers = len(urls)
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer handlerutil.RecoverWorker("proxypool-probe")
			defer wg.Done()
			for idx := range jobs {
				ok, latency, errStr := h.probePoolMember(ctx, pool, urls[idx])
				outcomes[idx] = outcome{ok: ok, latency: latency, errStr: errStr}
			}
		}()
	}
	for i := range urls {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	fastest := int64(-1)
	lastErr := ""
	for _, o := range outcomes {
		if o.ok {
			res.Alive++
			if fastest < 0 || o.latency < fastest {
				fastest = o.latency
			}
			continue
		}
		if o.errStr != "" {
			lastErr = o.errStr
		}
	}
	if res.Alive > 0 {
		res.OK = true
		if fastest > 0 {
			res.Latency = fastest
		}
		return res
	}
	res.Err = lastErr
	if res.Total > 1 {
		if lastErr == "" {
			res.Err = fmt.Sprintf("all %d proxies failed", res.Total)
		} else {
			res.Err = fmt.Sprintf("all %d proxies failed: %s", res.Total, lastErr)
		}
	}
	return res
}

// probePoolMember probes one member URL: relays through the upstream relay
// contract (plain GET with x-relay-target / x-relay-path), everything else
// through the pool's own proxy with the dual-target fallback.
func (h *DashboardHandler) probePoolMember(ctx context.Context, pool *db.ProxyPool, rawURL string) (ok bool, latencyMs int64, errStr string) {
	if pool.IsEdgeRelay() {
		return probeRelayURL(ctx, rawURL)
	}

	proxyParsed, err := url.Parse(rawURL)
	if err != nil {
		return false, 0, "invalid proxy URL format"
	}

	tr := &http.Transport{
		Proxy:             http.ProxyURL(proxyParsed),
		DisableKeepAlives: true,
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{
		Transport: tr,
		Timeout:   5 * time.Second,
	}

	// Dual probe: some networks block Google, which would report a working
	// proxy as dead. Fall back to a Cloudflare endpoint before giving up. The
	// reported latency always belongs to the attempt that decided the
	// outcome, so a slow primary failure never inflates a fast fallback.
	okPrimary, latencyPrimary, primaryErr := probeViaProxy(ctx, client, h.primaryProbeURL())
	if okPrimary {
		return true, latencyPrimary, ""
	}
	okSecondary, latencySecondary, secondaryErr := probeViaProxy(ctx, client, h.secondaryProbeURL())
	if okSecondary {
		return true, latencySecondary, ""
	}
	return false, 0, probeFailureMessage(primaryErr, secondaryErr)
}

// probeViaProxy runs one GET through the proxy and reports the round-trip
// latency of that single attempt.
func probeViaProxy(ctx context.Context, client *http.Client, probeURL string) (ok bool, latencyMs int64, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, probeURL, nil)
	if err != nil {
		return false, 0, err
	}

	start := time.Now()
	resp, err := client.Do(req)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		return false, 0, err
	}
	if resp.StatusCode >= 400 {
		return false, 0, fmt.Errorf("probe returned HTTP %d", resp.StatusCode)
	}
	return true, time.Since(start).Milliseconds(), nil
}

// probeFailureMessage prefers the fallback error, then the primary one, so a
// single reachable failure still explains itself.
func probeFailureMessage(primary, secondary error) string {
	if secondary != nil {
		return secondary.Error()
	}
	if primary != nil {
		return primary.Error()
	}
	return ""
}

// persistProbeOutcome writes one probe's terminal state and returns the status
// word and the error text to echo back.
//
// A failed probe deactivates the pool. The failure is the signal the request
// path would otherwise have to learn the hard way: a dead pool left active
// keeps drawing rotation traffic, and the delete guard counts an active pool as
// in use, so "Delete Failed" could never remove it. A passing probe never
// writes isActive=true — a health check reports what it measured, never the
// pool's enabled state, so a pool the operator disabled stays disabled.
//
// lastError, latency and lastTestedAt ride in the data blob so the dashboard
// row can show the verdict and its reason; UpdateProxyPool merges them and
// leaves the columns it was not handed alone.
func (h *DashboardHandler) persistProbeOutcome(id string, ok bool, latencyMs int64, errStr string) (status, errText string) {
	status = "passed"
	if !ok {
		status = "failed"
		latencyMs = 0
	}
	errText = errStr
	if !ok && errText == "" {
		errText = "connection timed out or failed"
	}
	updates := map[string]any{
		"testStatus":   status,
		"lastTestedAt": time.Now().UTC().Format(time.RFC3339),
		"lastError":    errText,
		"latency":      latencyMs,
	}
	if !ok {
		updates["isActive"] = false
	}
	_ = h.Repo.UpdateProxyPool(id, updates)
	return status, errText
}

// writePoolProbeResult persists one test's terminal state and mirrors it into
// the response, so the dashboard can repaint one row without a refetch. A
// failed pool stores latency 0: an unmeasured value must not be mistaken for a
// measured fast one.
func (h *DashboardHandler) writePoolProbeResult(w http.ResponseWriter, id string, res poolProbeResult) {
	status, errText := h.persistProbeOutcome(id, res.OK, res.Latency, res.Err)
	latency := res.Latency
	if !res.OK {
		latency = 0
	}
	body := map[string]any{
		"success": res.OK,
		"status":  status,
		"latency": latency,
		"alive":   res.Alive,
		"total":   res.Total,
	}
	if !res.OK {
		body["error"] = errText
	}
	handlerutil.WriteJSON(w, http.StatusOK, body)
}

// writeProbeResult is the no-usable-member failure path: still a persisted
// verdict, with zero counts, so the row leaves rotation.
func (h *DashboardHandler) writeProbeResult(w http.ResponseWriter, id string, ok bool, latencyMs int64, errStr string) {
	h.writePoolProbeResult(w, id, poolProbeResult{OK: ok, Latency: latencyMs, Err: errStr})
}

// primaryProbeURL and secondaryProbeURL fall back to the package defaults so a
// handler built as a bare struct literal still probes real endpoints.
func (h *DashboardHandler) primaryProbeURL() string {
	if h.PrimaryProbeURL == "" {
		return DefaultPrimaryProbeURL
	}
	return h.PrimaryProbeURL
}

func (h *DashboardHandler) secondaryProbeURL() string {
	if h.SecondaryProbeURL == "" {
		return DefaultSecondaryProbeURL
	}
	return h.SecondaryProbeURL
}

// probeRelayURL tests a deploy-relay URL the way upstream does: a plain GET to
// the relay URL with x-relay-target and x-relay-path headers (mirrors
// testVercelRelay in the Next.js dashboard). A relay answers HTTP requests, not
// CONNECT tunnels, so it is never dialed through http.ProxyURL.
func probeRelayURL(ctx context.Context, relayURL string) (ok bool, latencyMs int64, errStr string) {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, relayURL, nil)
	if err != nil {
		return false, 0, "invalid relay URL format"
	}
	req.Header.Set("x-relay-target", "https://httpbin.org")
	req.Header.Set("x-relay-path", "/get")
	tr := &http.Transport{
		DisableKeepAlives: true,
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{
		Transport: tr,
		Timeout:   10 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		msg := err.Error()
		var urlErr *url.Error
		if errors.As(err, &urlErr) && urlErr.Timeout() {
			msg = "Relay test timed out"
		}
		return false, 0, msg
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return false, 0, "relay test failed with status " + resp.Status
	}
	return true, time.Since(start).Milliseconds(), ""
}
