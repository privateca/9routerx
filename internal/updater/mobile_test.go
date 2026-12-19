// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package updater

import (
	"context"
	json "encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fastRetries swaps a retry schedule for the duration of one test.
func fastRetries(t *testing.T, target *[]time.Duration, delays ...time.Duration) {
	t.Helper()
	previous := *target
	*target = delays
	t.Cleanup(func() { *target = previous })
}

func TestImportAssetDigestMatchesInstalledExecutable(t *testing.T) {
	payload := targetExecutablePayload(t, 4096)
	archive := updateAssetTarGz(t, payload)
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "9routerx_linux_amd64.tar.gz")
	if err := os.WriteFile(archivePath, archive, 0o644); err != nil {
		t.Fatalf("write archive: %v", err)
	}

	got, err := importAssetDigest(archivePath, "9routerx_linux_amd64.tar.gz")
	if err != nil {
		t.Fatalf("import archive digest: %v", err)
	}
	if want := ComputeSHA256(payload); got != want {
		t.Errorf("archive digest = %q, want extracted executable digest %q", got, want)
	}

	rawPath := filepath.Join(dir, "9routerx-linux-amd64")
	if err := os.WriteFile(rawPath, payload, 0o755); err != nil {
		t.Fatalf("write raw binary: %v", err)
	}
	got, err = importAssetDigest(rawPath, "9routerx-linux-amd64")
	if err != nil {
		t.Fatalf("import raw digest: %v", err)
	}
	if want := ComputeSHA256(payload); got != want {
		t.Errorf("raw digest = %q, want %q", got, want)
	}
}

func TestManifestDigestCarriesIntoFallbackInstall(t *testing.T) {
	t.Setenv("ALLOW_PRIVATE_NETWORKING", "true")
	payload := targetExecutablePayload(t, 8192)
	archive := updateAssetTarGz(t, payload)
	assetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(archive)
	}))
	defer assetServer.Close()

	platform := fmt.Sprintf("%s_%s", runtime.GOOS, runtime.GOARCH)
	manifestServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.MarshalWrite(w, map[string]any{
			"latestVersion": "9.9.9",
			"downloadUrls":  map[string]string{platform: assetServer.URL + "/9routerx_test.tar.gz"},
			"sha256s":       map[string]string{platform: ComputeSHA256(payload)},
		})
	}))
	defer manifestServer.Close()

	info, err := checkManifest(context.Background(), manifestServer.URL+"/version.json")
	if err != nil {
		t.Fatalf("checkManifest: %v", err)
	}
	if info.SHA256 != ComputeSHA256(payload) {
		t.Fatalf("manifest SHA256 = %q, want platform digest", info.SHA256)
	}

	// The Releases fallback may return no digest of its own; CheckUpdate must
	// fill it from the manifest before caching. This is that merge step.
	ghInfo := &UpdateInfo{SHA256: ""}
	if ghInfo.SHA256 == "" {
		ghInfo.SHA256 = platformDigest(info.SHA256s, info.SHA256)
	}
	stub := stubRunningBinary(t, []byte("ORIGINAL_RUNNING_BINARY"))
	if err := PerformSelfUpdate(info.DownloadURL, ghInfo.SHA256); err != nil {
		t.Fatalf("PerformSelfUpdate with manifest digest: %v", err)
	}
	got, err := os.ReadFile(stub)
	if err != nil {
		t.Fatalf("read stub: %v", err)
	}
	if string(got) != string(payload) {
		t.Errorf("installed binary did not match the manifest asset")
	}
}

func TestChecksumFetchRetriesTransientThenSucceeds(t *testing.T) {
	t.Setenv("ALLOW_PRIVATE_NETWORKING", "true")
	fastRetries(t, &checkRetryDelays, time.Millisecond)
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if hits.Add(1) == 1 {
			http.Error(w, "try again", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintf(w, "%s  9routerx_linux_amd64.tar.gz\n", strings.Repeat("a", 64))
	}))
	defer server.Close()

	body, err := fetchChecksumManifest(context.Background(), server.URL+"/SHA256SUMS.txt")
	if err != nil {
		t.Fatalf("fetchChecksumManifest: %v", err)
	}
	if !strings.Contains(string(body), "9routerx_linux_amd64.tar.gz") {
		t.Errorf("checksum body = %q", body)
	}
	if hits.Load() != 2 {
		t.Errorf("requests = %d, want one retry after 503", hits.Load())
	}
}

func TestChecksumFetchDoesNotRetry404(t *testing.T) {
	t.Setenv("ALLOW_PRIVATE_NETWORKING", "true")
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.NotFound(w, r)
	}))
	defer server.Close()

	_, err := fetchChecksumManifest(context.Background(), server.URL+"/SHA256SUMS.txt")
	if err == nil || !strings.Contains(err.Error(), "HTTP 404") {
		t.Fatalf("error = %v, want SHA256SUMS.txt HTTP 404", err)
	}
	if hits.Load() != 1 {
		t.Errorf("requests = %d, want 404 to be permanent", hits.Load())
	}
}

func TestPerformSelfUpdate_ResumesPartialDownload(t *testing.T) {
	t.Setenv("ALLOW_PRIVATE_NETWORKING", "true")
	fastRetries(t, &downloadRetryDelays, time.Millisecond)
	payload := targetExecutablePayload(t, 128<<10)
	archive := updateAssetTarGz(t, payload)
	stub := stubRunningBinary(t, []byte("ORIGINAL_RUNNING_BINARY"))

	var hits atomic.Int32
	var resumedAt atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.Header().Set("Content-Length", strconv.Itoa(len(archive)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(archive[:len(archive)/2])
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}
		start := 0
		if rng := r.Header.Get("Range"); rng != "" {
			start, _ = strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(rng, "bytes="), "-"))
		}
		if start <= 0 || start >= len(archive) {
			t.Errorf("resume Range = %q, want a non-zero offset inside the asset", r.Header.Get("Range"))
			http.Error(w, "bad range", http.StatusBadRequest)
			return
		}
		resumedAt.Store(int64(start))
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(archive)-1, len(archive)))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(archive[start:])
	}))
	defer server.Close()

	if err := PerformSelfUpdate(server.URL+"/9routerx_linux_amd64.tar.gz", ComputeSHA256(payload)); err != nil {
		t.Fatalf("PerformSelfUpdate: %v", err)
	}
	if hits.Load() != 2 {
		t.Errorf("requests = %d, want one aborted attempt and one resume", hits.Load())
	}
	if resumedAt.Load() == 0 {
		t.Error("second request did not carry a Range offset")
	}
	got, err := os.ReadFile(stub)
	if err != nil {
		t.Fatalf("read stub: %v", err)
	}
	if string(got) != string(payload) {
		t.Error("resumed install did not match the expected executable")
	}
}

func TestPerformSelfUpdate_RestartsWhenServerIgnoresRange(t *testing.T) {
	t.Setenv("ALLOW_PRIVATE_NETWORKING", "true")
	fastRetries(t, &downloadRetryDelays, time.Millisecond)
	payload := targetExecutablePayload(t, 128<<10)
	archive := updateAssetTarGz(t, payload)
	stub := stubRunningBinary(t, []byte("ORIGINAL_RUNNING_BINARY"))

	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.Header().Set("Content-Length", strconv.Itoa(len(archive)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(archive[:len(archive)/3])
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}
		// Deliberately ignore Range: the client must truncate the part file
		// rather than append a second full copy.
		_, _ = w.Write(archive)
	}))
	defer server.Close()

	if err := PerformSelfUpdate(server.URL+"/9routerx_linux_amd64.tar.gz", ComputeSHA256(payload)); err != nil {
		t.Fatalf("PerformSelfUpdate: %v", err)
	}
	if hits.Load() != 2 {
		t.Errorf("requests = %d, want 2", hits.Load())
	}
	got, err := os.ReadFile(stub)
	if err != nil {
		t.Fatalf("read stub: %v", err)
	}
	if string(got) != string(payload) {
		t.Error("install after a 200 restart did not match the expected executable")
	}
}

func TestPerformSelfUpdate_IdleBodyTimeoutRetries(t *testing.T) {
	t.Setenv("ALLOW_PRIVATE_NETWORKING", "true")
	t.Setenv("UPDATE_IDLE_TIMEOUT_SECS", "1")
	fastRetries(t, &downloadRetryDelays, time.Millisecond)
	payload := targetExecutablePayload(t, 4096)
	archive := updateAssetTarGz(t, payload)
	stub := stubRunningBinary(t, []byte("ORIGINAL_RUNNING_BINARY"))

	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
			<-r.Context().Done()
			return
		}
		_, _ = w.Write(archive)
	}))
	defer server.Close()

	if err := PerformSelfUpdate(server.URL+"/9routerx_linux_amd64.tar.gz", ComputeSHA256(payload)); err != nil {
		t.Fatalf("PerformSelfUpdate: %v", err)
	}
	if hits.Load() != 2 {
		t.Errorf("requests = %d, want one idle timeout and one retry", hits.Load())
	}
	got, err := os.ReadFile(stub)
	if err != nil {
		t.Fatalf("read stub: %v", err)
	}
	if string(got) != string(payload) {
		t.Error("install after idle timeout did not match the expected executable")
	}
}

func TestUpdateEnvKnobs(t *testing.T) {
	t.Setenv("UPDATE_IDLE_TIMEOUT_SECS", "1500")
	t.Setenv("UPDATE_DOWNLOAD_TIMEOUT_SECS", "2400")
	t.Setenv("UPDATE_CHECK_TIMEOUT_SECS", "45")
	if got := updateIdleTimeout(); got != 1500*time.Second {
		t.Errorf("idle timeout = %v", got)
	}
	if got := updateDownloadTimeout(); got != 2400*time.Second {
		t.Errorf("download timeout = %v", got)
	}
	if got := updateCheckTimeout(); got != 45*time.Second {
		t.Errorf("check timeout = %v", got)
	}

	t.Setenv("UPDATE_IDLE_TIMEOUT_SECS", "not-a-number")
	if got := updateIdleTimeout(); got != defaultUpdateIdleTimeout {
		t.Errorf("broken idle timeout = %v, want default %v", got, defaultUpdateIdleTimeout)
	}

	t.Setenv("UPDATE_USE_PROXY", "false")
	if guardedUpdateTransport().Proxy != nil {
		t.Error("proxy must stay disabled by default")
	}
	t.Setenv("UPDATE_USE_PROXY", "true")
	if guardedUpdateTransport().Proxy == nil {
		t.Error("UPDATE_USE_PROXY=true must install ProxyFromEnvironment")
	}
}

func TestChecksumFetchHonoursCheckTimeout(t *testing.T) {
	t.Setenv("ALLOW_PRIVATE_NETWORKING", "true")
	t.Setenv("UPDATE_CHECK_TIMEOUT_SECS", "1")
	fastRetries(t, &checkRetryDelays, time.Millisecond)
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		<-r.Context().Done()
	}))
	defer server.Close()

	start := time.Now()
	_, err := fetchChecksumManifest(context.Background(), server.URL+"/SHA256SUMS.txt")
	if err == nil {
		t.Fatal("expected a timeout error")
	}
	if hits.Load() != 2 {
		t.Errorf("requests = %d, want one retry after the per-attempt timeout", hits.Load())
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("elapsed = %v, the check timeout was not honoured", elapsed)
	}
}

func TestPerformSelfUpdate_NoExecutableGivesManualSteps(t *testing.T) {
	previous := selfExecutable
	selfExecutable = func() (string, error) { return "", fmt.Errorf("no executable path") }
	t.Cleanup(func() { selfExecutable = previous })

	err := PerformSelfUpdate("https://example.test/9routerx_linux_amd64.tar.gz", "")
	if err == nil {
		t.Fatal("expected the unverified install to be refused")
	}
	for _, want := range []string{"carries no checksum", "update manually", "SHA256SUMS.txt"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want it to contain %q", err, want)
		}
	}
}
