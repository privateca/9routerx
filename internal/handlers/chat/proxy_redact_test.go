// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import "testing"

func TestRedactProxyURL_DropsUserinfo(t *testing.T) {
	cases := map[string]string{
		"http://user:pass@host:8080": "http://host:8080",
		"socks5://u:p@1.2.3.4:1080":  "socks5://1.2.3.4:1080",
		"http://user@host:3128/path": "http://host:3128",
		"http://host:8080":           "http://host:8080",
		"://bad":                     "<invalid-proxy-url>",
	}
	for in, want := range cases {
		if got := redactProxyURL(in); got != want {
			t.Errorf("redactProxyURL(%q) = %q, want %q", in, got, want)
		}
	}
}
