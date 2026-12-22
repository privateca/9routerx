// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Ollama's native streaming protocol is NDJSON, not Server-Sent Events: a
// healthy stream answers application/x-ndjson with one JSON object per line
// and no data: framing. The non-SSE guard in ForwardOpenAI reads a 200 that is
// not an event stream as one document, and concatenated NDJSON lines fail that
// parse. The exemption is scoped to providers whose declared wire is Ollama's;
// any other upstream answering NDJSON is still the anomaly the guard catches.

const ndjsonContentType = "application/x-ndjson"

// ollamaFamily reports whether a provider speaks Ollama's native wire.
func ollamaFamily(provider string) bool {
	switch provider {
	case "ollama", "ollama-local":
		return true
	}
	return false
}

// isOllamaNDJSONResponse reports whether an upstream response is Ollama's
// native NDJSON stream, which the non-SSE guard must not read as a body.
func isOllamaNDJSONResponse(provider string, h http.Header) bool {
	return ollamaFamily(provider) && strings.Contains(strings.ToLower(h.Get("Content-Type")), ndjsonContentType)
}

// relayOllamaNDJSON streams Ollama's native NDJSON body to the client as it
// arrives, keeping the upstream's media type and every byte it sent. buf is the
// response log buffer; nil is fine.
func relayOllamaNDJSON(w http.ResponseWriter, upstream io.Reader, buf io.Writer) error {
	w.Header().Set("Content-Type", ndjsonContentType)
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	if flusher != nil {
		flusher.Flush()
	}
	chunk := make([]byte, 4096)
	for {
		n, err := upstream.Read(chunk)
		if n > 0 {
			if buf != nil {
				_, _ = buf.Write(chunk[:n])
			}
			if _, werr := w.Write(chunk[:n]); werr != nil {
				return fmt.Errorf("write stream to client: %w", werr)
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			// HTTP 200 is already on the wire; report the abort so the request
			// log records a failure rather than a clean turn.
			return fmt.Errorf("read upstream stream: %w", err)
		}
	}
}
