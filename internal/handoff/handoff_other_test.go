//go:build !darwin && !linux

// 9RouterX — source port and modifications by https://github.com/yanstd888/
package handoff

import (
	"errors"
	"testing"
	"time"
)

// On Windows the handoff is a stub: Active stays false, and the restart path
// gets ErrUnsupported so it can fall back to the old sequence.
func TestStubIsOffAndSaysSo(t *testing.T) {
	t.Setenv(Env, "1")
	if !Enabled() {
		t.Fatal("Enabled should follow the env")
	}
	if Active() {
		t.Fatal("Active must stay false where the handoff is unsupported")
	}
	if _, err := Open(t.TempDir(), "/apps/9routerx"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Open = %v", err)
	}
	if got, err := Take(t.TempDir(), "/apps/9routerx", Hello{PID: 1}, time.Second); got != nil || err != nil {
		t.Fatalf("Take = %v, %v", got, err)
	}
	if err := Hold(nil); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Hold = %v", err)
	}
	if ServeListener() != nil || Held() {
		t.Fatal("the stub holds nothing")
	}
}

// Without the env nothing opts in, on every platform.
func TestOffByDefault(t *testing.T) {
	t.Setenv(Env, "")
	if Enabled() || Active() {
		t.Fatal("the handoff must be opt-in")
	}
}
