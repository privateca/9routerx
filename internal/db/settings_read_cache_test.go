// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import "testing"

// TestGetGuardrailsEnabledCachedUntilSettingsWrite pins the kill-switch cache:
// the answer is reused between writes, a write through the repo lands on the
// very next read, and a row changed around the repo is not seen until an
// explicit invalidation (or the TTL) drops it.
func TestGetGuardrailsEnabledCachedUntilSettingsWrite(t *testing.T) {
	r := openEphemeralSchemaDB(t)

	if !r.GetGuardrailsEnabled() {
		t.Fatal("default guardrailsEnabled = false, want true")
	}
	// Direct SQL bypasses updateSettings: the generation does not move, so the
	// cached answer must still be served.
	if _, err := r.RawDB().Exec(`INSERT INTO settings (id, data) VALUES (1, '{"guardrailsEnabled":false}') ON CONFLICT(id) DO UPDATE SET data = excluded.data`); err != nil {
		t.Fatalf("raw settings write: %v", err)
	}
	if !r.GetGuardrailsEnabled() {
		t.Fatal("cached answer changed without a repo write")
	}
	r.InvalidateSettingsReadCache()
	if r.GetGuardrailsEnabled() {
		t.Fatal("InvalidateSettingsReadCache did not drop the cached answer")
	}
	// A repo write bumps the generation, so the next read recomputes.
	if err := r.SetGuardrailsEnabled(true); err != nil {
		t.Fatalf("SetGuardrailsEnabled(true): %v", err)
	}
	if !r.GetGuardrailsEnabled() {
		t.Fatal("guardrailsEnabled = false after SetGuardrailsEnabled(true)")
	}
	if err := r.SetGuardrailsEnabled(false); err != nil {
		t.Fatalf("SetGuardrailsEnabled(false): %v", err)
	}
	if r.GetGuardrailsEnabled() {
		t.Fatal("guardrailsEnabled = true after SetGuardrailsEnabled(false)")
	}
}

// TestGetRateLimitDefaultsCachedUntilSettingsWrite pins the rate-limit fallback
// cache: repo writes land immediately, raw row changes wait for the TTL, and
// the cached value is a copy the caller cannot poison.
func TestGetRateLimitDefaultsCachedUntilSettingsWrite(t *testing.T) {
	r := openEphemeralSchemaDB(t)

	first := r.GetRateLimitDefaults()
	if first.Enabled || first.RPM != 0 || first.TPM != 0 || first.WindowSeconds != DefaultRateLimitSeconds {
		t.Fatalf("fresh defaults = %+v", first)
	}
	// Raw write bypassing updateSettings: the cached answer stays.
	if _, err := r.RawDB().Exec(`INSERT INTO settings (id, data) VALUES (1, '{"rateLimitEnabled":true,"defaultRpm":30,"defaultTpm":1000,"rateWindowSeconds":120}') ON CONFLICT(id) DO UPDATE SET data = excluded.data`); err != nil {
		t.Fatalf("raw settings write: %v", err)
	}
	if got := r.GetRateLimitDefaults(); got.Enabled || got.RPM != 0 {
		t.Fatalf("cached defaults changed without a repo write: %+v", got)
	}
	// A repo write recomputes on the next read.
	if err := r.SetRateLimitDefaults(RateLimitDefaults{Enabled: true, RPM: 60, TPM: 2000, WindowSeconds: 30}); err != nil {
		t.Fatalf("SetRateLimitDefaults: %v", err)
	}
	got := r.GetRateLimitDefaults()
	if !got.Enabled || got.RPM != 60 || got.TPM != 2000 || got.WindowSeconds != 30 {
		t.Fatalf("defaults after write = %+v, want enabled rpm=60 tpm=2000 window=30", got)
	}
	// A returned value is a copy: mutating it must not poison the cache.
	got.RPM = 999
	if again := r.GetRateLimitDefaults(); again.RPM != 60 {
		t.Fatalf("cached defaults mutated by caller: %+v", again)
	}
}
