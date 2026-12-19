// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id

// Package proxyprobe checks one candidate proxy URL against the dual probe
// targets shared by the harvester and the pool health sweeper, so both agree
// on what "this proxy works" means.
package proxyprobe

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// Default probe targets: a 204 endpoint first, a plain trace page second.
const (
	DefaultPrimaryProbeURL   = "https://www.google.com/generate_204"
	DefaultSecondaryProbeURL = "https://cloudflare.com/cdn-cgi/trace"
)

// Probe reports whether proxyURL can fetch either target within timeout. The
// primary is tried first; the secondary only runs when the primary fails, so a
// healthy proxy costs one request.
func Probe(ctx context.Context, proxyURL string, timeout time.Duration, primary, secondary string) bool {
	parsed, err := url.Parse(proxyURL)
	if err != nil {
		return false
	}
	tr := &http.Transport{
		Proxy:             http.ProxyURL(parsed),
		DisableKeepAlives: true,
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr, Timeout: timeout}
	if probeOnce(ctx, client, primary) {
		return true
	}
	return probeOnce(ctx, client, secondary)
}

// probeOnce runs one GET and treats any 4xx/5xx as a failure, matching the
// dashboard pool test.
func probeOnce(ctx context.Context, client *http.Client, probeURL string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, probeURL, nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		return false
	}
	return resp.StatusCode < 400
}
