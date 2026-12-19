// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package proxy

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDoRequest_407IsExplicitAndNeverReplaysDirect(t *testing.T) {
	var originHits atomic.Int64
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		originHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer origin.Close()

	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Proxy-Authenticate", `Basic realm="quota"`)
		w.WriteHeader(http.StatusProxyAuthRequired)
	}))
	defer proxySrv.Close()

	pu, err := url.Parse(proxySrv.URL)
	if err != nil {
		t.Fatal(err)
	}
	pu.User = url.UserPassword("alice", "s3cr#t")
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(pu)}}

	if _, err := DoRequest(context.Background(), client, http.MethodGet, origin.URL, nil, nil); err == nil {
		t.Fatal("want a 407 error")
	} else {
		msg := err.Error()
		for _, want := range []string{"proxy authentication required (407)", "alice", "s3cr%23t", "quota"} {
			if !strings.Contains(msg, want) {
				t.Fatalf("error %q missing %q", msg, want)
			}
		}
	}
	if n := originHits.Load(); n != 0 {
		t.Fatalf("origin hit %d times: a 407 must never replay direct", n)
	}
}

func TestIsProxyAuthFailure(t *testing.T) {
	if !isProxyAuthFailure(errors.New("Proxy Authentication Required"), nil) {
		t.Fatal("CONNECT 407 error not recognised")
	}
	if !isProxyAuthFailure(nil, &http.Response{StatusCode: http.StatusProxyAuthRequired}) {
		t.Fatal("407 response not recognised")
	}
	if isProxyAuthFailure(nil, &http.Response{StatusCode: http.StatusForbidden}) {
		t.Fatal("403 is not a 407")
	}
}
