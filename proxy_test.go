package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// errReader simulates an upstream that writes data then returns an error.
type errReader struct {
	data []byte
	sent bool
}

func (e *errReader) Read(p []byte) (int, error) {
	if !e.sent {
		n := copy(p, e.data)
		e.sent = true
		return n, fmt.Errorf("upstream error")
	}
	return 0, io.EOF
}

// errReaderNoData simulates an upstream that fails before sending any data.
type errReaderNoData struct{}

func (e *errReaderNoData) Read(p []byte) (int, error) {
	return 0, fmt.Errorf("upstream error")
}

func TestProxyHandler_StreamingErrorAfterData(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)

	// Upstream sends "hello" then errors.
	up := &errReader{data: []byte("hello")}
	ProxyHandler(rec, req, up)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	if body != "hello" {
		t.Fatalf("expected body 'hello', got %q", body)
	}
	if body == "Internal Server Error" {
		t.Fatalf("unexpected error message in streaming body")
	}
}

func TestProxyHandler_NonStreamingErrorBeforeHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)

	// Upstream errors immediately without sending data.
	up := &errReaderNoData{}
	ProxyHandler(rec, req, up)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected status 502, got %d", rec.Code)
	}
	if rec.Body.String() != "Bad Gateway\n" {
		t.Fatalf("expected body 'Bad Gateway', got %q", rec.Body.String())
	}
}