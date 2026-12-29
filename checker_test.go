package webrtccheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckLocalServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Permissions-Policy", "camera=(self), microphone=(self)")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := Check(ctx, srv.URL, 40)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	if !res.BufferHealthy {
		t.Fatalf("expected BufferHealthy=true, got %+v", res)
	}
	if res.SecurityHeaders["X-Content-Type-Options"] != "nosniff" {
		t.Fatalf("expected nosniff header, got %+v", res.SecurityHeaders)
	}
}

func TestCheckInvalidScheme(t *testing.T) {
	if _, err := Check(context.Background(), "ftp://example.com", 40); err == nil {
		t.Fatal("expected error for non-http scheme")
	}
}
