// 9RouterX — source port and modifications by https://github.com/yanstd888/
package webhooks

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

var testEvent = Event{Type: EventQuotaExceeded, Title: "Quota Exceeded", Body: "team acme hit its budget", Severity: SeverityWarn}

func TestPushoverAdapterDeliversForm(t *testing.T) {
	pointAtTestServer(t)
	var got atomic.Pointer[url.Values]
	var contentType atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		v := r.PostForm
		got.Store(&v)
		contentType.Store(r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	target := NewTarget(TargetPushover, srv.URL+"?token=tok-1&user=usr-1")
	if target.Type() != TargetPushover || !target.Enabled() {
		t.Fatalf("target = %v %v, want an enabled pushover", target.Type(), target.Enabled())
	}
	if err := target.Send(testEvent); err != nil {
		t.Fatalf("Send: %v", err)
	}
	v := *got.Load()
	if v.Get("token") != "tok-1" || v.Get("user") != "usr-1" {
		t.Fatalf("credentials = %q/%q, want the ones from the configured URL", v.Get("token"), v.Get("user"))
	}
	if v.Get("title") != testEvent.Title || !strings.Contains(v.Get("message"), testEvent.Body) {
		t.Fatalf("message = %+v", v)
	}
	if ct, _ := contentType.Load().(string); !strings.HasPrefix(ct, "application/x-www-form-urlencoded") {
		t.Fatalf("content type = %q, want form-encoded", ct)
	}
}

func TestDingTalkAdapterDeliversText(t *testing.T) {
	srv, hits, bodies := captureServer(t)
	pointAtTestServer(t)

	target := NewTarget(TargetDingTalk, srv.URL+"?access_token=tok-1")
	if target.Type() != TargetDingTalk || !target.Enabled() {
		t.Fatalf("target = %v %v, want an enabled dingtalk", target.Type(), target.Enabled())
	}
	if err := target.Send(testEvent); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("server hits = %d, want 1", hits.Load())
	}
	body := <-bodies
	if body["msgtype"] != "text" {
		t.Fatalf("msgtype = %v, want text", body["msgtype"])
	}
	text, _ := body["text"].(map[string]any)
	if content, _ := text["content"].(string); !strings.Contains(content, testEvent.Title) || !strings.Contains(content, testEvent.Body) {
		t.Fatalf("content = %q", content)
	}
}

func TestServerChanAdapterDeliversQuery(t *testing.T) {
	pointAtTestServer(t)
	var got atomic.Pointer[url.Values]
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		got.Store(&q)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	target := NewTarget(TargetServerChan, srv.URL+"/SCTkey.send")
	if target.Type() != TargetServerChan || !target.Enabled() {
		t.Fatalf("target = %v %v, want an enabled serverchan", target.Type(), target.Enabled())
	}
	if err := target.Send(testEvent); err != nil {
		t.Fatalf("Send: %v", err)
	}
	q := *got.Load()
	if q.Get("title") != testEvent.Title || !strings.Contains(q.Get("desp"), testEvent.Body) {
		t.Fatalf("query = %+v", q)
	}
}

func TestPushChannelWithoutURLIsDisabled(t *testing.T) {
	for _, typ := range []string{TargetPushover, TargetDingTalk, TargetServerChan} {
		target := NewTarget(typ, "")
		if target == nil || target.Enabled() {
			t.Fatalf("%s without a url = %v, want a disabled target", typ, target)
		}
	}
}
