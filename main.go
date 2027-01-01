package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"sync/atomic"
)

// ProxyHandler simulates the proxy logic where the issue occurs.
// It now correctly handles upstream closure during streaming without appending error messages to the body.
func ProxyHandler(w http.ResponseWriter, r *http.Request, upstream io.Reader) {
	// Use a flag to track if headers have been written
	var headersWritten atomic.Bool
	
	// Create a wrapper around the ResponseWriter to intercept writes
	wrappedWriter := &responseWriterWrapper{
		ResponseWriter: w,
		headersWritten: &headersWritten,
		buffer:         &bytes.Buffer{},
	}
	
	// Copy data from upstream to the wrapped writer
	_, err := io.Copy(wrappedWriter, upstream)
	if err != nil {
		// If an error occurred after headers were written, do not append error to body
		if headersWritten.Load() {
			log.Printf("Upstream error: %v (headers already sent, suppressing error body)", err)
			return
		}
		// If headers were not written, we can safely write the error
		log.Printf("Upstream error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
		return
	}
	
	// If copy succeeded, ensure headers are written if not already done
	if !headersWritten.Load() {
		wrappedWriter.WriteHeader(http.StatusOK)
	}
}

// responseWriterWrapper wraps http.ResponseWriter to track header writes
type responseWriterWrapper struct {
	http.ResponseWriter
	headersWritten *atomic.Bool
	buffer         *bytes.Buffer
}

func (w *responseWriterWrapper) WriteHeader(status int) {
	if !w.headersWritten.Load() {
		w.ResponseWriter.WriteHeader(status)
		w.headersWritten.Store(true)
	}
}

func (w *responseWriterWrapper) Write(b []byte) (int, error) {
	if !w.headersWritten.Load() {
		w.headersWritten.Store(true)
		// Only write headers if they haven't been written yet.
		// We must ensure we don't call WriteHeader again if it was already called explicitly.
		// The WriteHeader method handles the atomic check, so we just call it here to ensure state consistency.
		w.ResponseWriter.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func main() {
	log.Println("Proxy logic ready for integration.")
}