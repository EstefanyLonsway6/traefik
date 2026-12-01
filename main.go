package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

// trackingResponseWriter wraps http.ResponseWriter to detect whether any
// headers or body bytes have already been sent to the client.
type trackingResponseWriter struct {
	http.ResponseWriter
	wroteHeader bool
	wroteBody   bool
}

func (t *trackingResponseWriter) WriteHeader(statusCode int) {
	t.wroteHeader = true
	t.ResponseWriter.WriteHeader(statusCode)
}

func (t *trackingResponseWriter) Write(b []byte) (int, error) {
	// WriteHeader is implicitly called by the underlying ResponseWriter
	// when Write is invoked, so we mark both flags.
	t.wroteHeader = true
	t.wroteBody = true
	return t.ResponseWriter.Write(b)
}

// ProxyHandler simulates the proxy logic where the issue occurs.
// It copies the upstream response to the downstream client while handling
// upstream errors appropriately for streaming and non‑streaming responses.
func ProxyHandler(w http.ResponseWriter, r *http.Request, upstream io.Reader) {
	trw := &trackingResponseWriter{ResponseWriter: w}

	// Perform the copy loop.
	_, err := io.Copy(trw, upstream)
	if err != nil {
		// If any part of the response body has already been sent, we cannot
		// modify the HTTP status code. Instead, we close the client connection
		// to signal an abrupt termination without corrupting the stream.
		if trw.wroteBody {
			log.Printf("Upstream error after headers sent: %v", err)
			if hj, ok := w.(http.Hijacker); ok {
				if conn, _, hijackErr := hj.Hijack(); hijackErr == nil {
					_ = conn.Close()
				}
			}
			return
		}

		// No body has been written yet – we can safely return an error status.
		log.Printf("Upstream error before headers sent: %v", err)
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}
}

func main() {
	fmt.Println("Proxy logic ready for integration.")
}