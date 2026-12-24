// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import "testing"

// TestParseSettings_AdmissionBounds pins the provider admission gate bounds:
// explicit positive values read through, while absent, zero, negative or
// wrongly typed values keep the shipped defaults.
func TestParseSettings_AdmissionBounds(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		wantConc  int
		wantQueue int
	}{
		{name: "absent keys keep defaults", raw: `{}`, wantConc: DefaultProviderMaxConcurrency, wantQueue: DefaultProviderMaxQueue},
		{name: "explicit values parse", raw: `{"providerMaxConcurrency": 32, "providerMaxQueue": 256}`, wantConc: 32, wantQueue: 256},
		{name: "zero keeps defaults", raw: `{"providerMaxConcurrency": 0, "providerMaxQueue": 0}`, wantConc: DefaultProviderMaxConcurrency, wantQueue: DefaultProviderMaxQueue},
		{name: "negative keeps defaults", raw: `{"providerMaxConcurrency": -4, "providerMaxQueue": -1}`, wantConc: DefaultProviderMaxConcurrency, wantQueue: DefaultProviderMaxQueue},
		{name: "wrongly typed keeps defaults", raw: `{"providerMaxConcurrency": "many", "providerMaxQueue": true}`, wantConc: DefaultProviderMaxConcurrency, wantQueue: DefaultProviderMaxQueue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, ok := parseSettings(tt.raw)
			if !ok {
				t.Fatalf("parseSettings(%s) not ok", tt.raw)
			}
			if s.ProviderMaxConcurrency != tt.wantConc {
				t.Fatalf("ProviderMaxConcurrency = %d, want %d", s.ProviderMaxConcurrency, tt.wantConc)
			}
			if s.ProviderMaxQueue != tt.wantQueue {
				t.Fatalf("ProviderMaxQueue = %d, want %d", s.ProviderMaxQueue, tt.wantQueue)
			}
		})
	}
}

// TestGetAdmissionSettingsRoundTrip pins the repo path the chat handler reads
// at construction and the settings handler re-reads on update.
func TestGetAdmissionSettingsRoundTrip(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	r := NewRepo(database)

	if conc, queue := r.GetAdmissionSettings(); conc != DefaultProviderMaxConcurrency || queue != DefaultProviderMaxQueue {
		t.Fatalf("fresh install = (%d, %d), want defaults (%d, %d)", conc, queue, DefaultProviderMaxConcurrency, DefaultProviderMaxQueue)
	}
	if err := r.UpdateSettingsRaw(map[string]any{"providerMaxConcurrency": 24, "providerMaxQueue": 96}); err != nil {
		t.Fatalf("UpdateSettingsRaw: %v", err)
	}
	if conc, queue := r.GetAdmissionSettings(); conc != 24 || queue != 96 {
		t.Fatalf("after update = (%d, %d), want (24, 96)", conc, queue)
	}
}
