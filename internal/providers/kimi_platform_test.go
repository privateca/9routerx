// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import "testing"

func TestIsKimiPlatformAPIKeyShape(t *testing.T) {
	tests := []struct {
		key  string
		want bool
	}{
		{"sk-moonshot-platform", true},
		{"sk-kimi-abc", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := IsKimiPlatformAPIKeyShape(tt.key); got != tt.want {
			t.Errorf("IsKimiPlatformAPIKeyShape(%q) = %v, want %v", tt.key, got, tt.want)
		}
	}
}
