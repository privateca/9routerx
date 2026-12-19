package freemilk

import "testing"

func resetGate(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		SetEnabledProvider(nil)
		SetEnabled(false)
	})
}

func TestEnabledProviderWinsOverStaticFallback(t *testing.T) {
	resetGate(t)
	SetEnabled(false)
	SetEnabledProvider(func() bool { return true })
	if !Enabled() {
		t.Fatal("provider must win over the static fallback")
	}
}

func TestEnabledPanickingProviderFallsBack(t *testing.T) {
	resetGate(t)
	SetEnabled(false)
	SetEnabledProvider(func() bool { panic("repo not ready") })
	if Enabled() {
		t.Fatal("panicking provider must fall back to the static value")
	}
	SetEnabled(true)
	if !Enabled() {
		t.Fatal("panicking provider must fall back to the current static value")
	}
}

func TestEnabledNilProviderRestoresStaticFallback(t *testing.T) {
	resetGate(t)
	SetEnabled(true)
	SetEnabledProvider(func() bool { return false })
	if Enabled() {
		t.Fatal("provider must win")
	}
	SetEnabledProvider(nil)
	if !Enabled() {
		t.Fatal("nil provider must restore the static fallback")
	}
}
