package freemilk

import (
	"bytes"
	"errors"
	"net/http"
	"sync/atomic"
)

var (
	enabled     atomic.Bool
	enabledFrom atomic.Pointer[func() bool]
	ErrDisabled = errors.New("FreeMilk nonaktif. Aktifkan lewat tombol FreeMilk di dashboard atau FREEMILK_ENABLED=true")
)

// SetEnabled sets the static fallback gate (FREEMILK_ENABLED or a test).
func SetEnabled(v bool) { enabled.Store(v) }

// SetEnabledProvider makes fn the live source of truth (the settings row).
// A nil fn restores the static fallback. The provider runs on every check, so
// it must handle a repository that is not ready yet and fall back to env.
func SetEnabledProvider(fn func() bool) {
	if fn == nil {
		enabledFrom.Store(nil)
		return
	}
	enabledFrom.Store(&fn)
}

// Enabled reports the effective gate. A provider that panics or is absent
// falls back to the static value instead of taking the process down.
func Enabled() (on bool) {
	if fn := enabledFrom.Load(); fn != nil {
		defer func() {
			if recover() != nil {
				on = enabled.Load()
			}
		}()
		return (*fn)()
	}
	return enabled.Load()
}

type UpstreamError struct {
	Status  int
	Message string
	Host    string
}

func (e *UpstreamError) Error() string { return e.Message }

// Classify never returns the raw response, which can contain account data.
func Classify(status int, body []byte) *UpstreamError { return classify(status, body, "") }

// classify adds the rejecting host to the message. Only the host is kept:
// the body can contain account data and must never reach the log.
func classify(status int, body []byte, host string) *UpstreamError {
	lower := bytes.ToLower(body)
	for _, word := range []string{"allowance", "out of sips", "insufficient", "quota"} {
		if bytes.Contains(lower, []byte(word)) {
			return upstreamError(http.StatusTooManyRequests, "freemilk: kuota harian akun habis", host)
		}
	}
	switch status {
	case http.StatusUnauthorized:
		return upstreamError(status, "freemilk: sesi ditolak, silakan login kembali", host)
	case http.StatusForbidden:
		return upstreamError(status, "freemilk: akses klien ditolak. Periksa izin integrasi dan dukungan versi klien", host)
	case http.StatusTooManyRequests:
		return upstreamError(status, "freemilk: terlalu banyak permintaan", host)
	}
	if status < 400 || status > 599 {
		status = http.StatusBadGateway
	}
	return upstreamError(status, "freemilk: permintaan ke layanan gagal", host)
}

func upstreamError(status int, message, host string) *UpstreamError {
	e := &UpstreamError{Status: status, Message: message, Host: host}
	if host != "" && (status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusTooManyRequests) {
		e.Message += " [" + host + "]"
	}
	return e
}
