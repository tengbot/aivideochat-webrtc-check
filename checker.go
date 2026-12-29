// Package webrtccheck provides zero-dependency HTTP cold-start latency,
// TLS handshake timing, and browser media security-header checks for
// browser-based live AI video chat endpoints such as https://aivideochat.im/.
package webrtccheck

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"strings"
	"time"
)

// Result holds timing and security-header diagnostics for one probe.
type Result struct {
	URL                string            `json:"url"`
	StatusCode         int               `json:"status_code"`
	DNSMS              int64             `json:"dns_ms"`
	TLSMS              int64             `json:"tls_ms"`
	TTFBMS             int64             `json:"ttfb_ms"`
	TotalMS            int64             `json:"total_ms"`
	TrialSeconds       float64           `json:"trial_seconds"`
	RecommendedBufferS float64           `json:"recommended_buffer_s"`
	BufferHealthy      bool              `json:"buffer_healthy"`
	SecurityHeaders    map[string]string `json:"security_headers"`
}

// RecommendedHeaders lists browser headers that matter for WebRTC camera/mic apps.
var RecommendedHeaders = []string{
	"Strict-Transport-Security",
	"Permissions-Policy",
	"X-Content-Type-Options",
	"Content-Security-Policy",
	"Referrer-Policy",
}

// Check measures HTTPS handshake and TTFB timing for targetURL and checks whether
// trialSeconds exceeds a safe warmup budget (cold-start * 2 + 12s first-frame slack).
func Check(ctx context.Context, targetURL string, trialSeconds float64) (Result, error) {
	if !strings.HasPrefix(targetURL, "https://") && !strings.HasPrefix(targetURL, "http://") {
		return Result{}, fmt.Errorf("targetURL must start with http:// or https://")
	}
	if trialSeconds <= 0 {
		trialSeconds = 40
	}

	var (
		tStart, tDNS, tTLS time.Time
		dnsMS, tlsMS, ttfb int64
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("User-Agent", "aivideochat-webrtc-check/0.1.0")

	trace := &httptrace.ClientTrace{
		DNSStart:             func(httptrace.DNSStartInfo) { tDNS = time.Now() },
		DNSDone:              func(httptrace.DNSDoneInfo) { dnsMS = time.Since(tDNS).Milliseconds() },
		TLSHandshakeStart:    func() { tTLS = time.Now() },
		TLSHandshakeDone:     func(tls.ConnectionState, error) { tlsMS = time.Since(tTLS).Milliseconds() },
		GotFirstResponseByte: func() { ttfb = time.Since(tStart).Milliseconds() },
	}
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))

	client := &http.Client{Timeout: 15 * time.Second}
	tStart = time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	_, _ = io.CopyN(io.Discard, resp.Body, 4096)
	totalMS := time.Since(tStart).Milliseconds()

	sec := make(map[string]string, len(RecommendedHeaders))
	for _, h := range RecommendedHeaders {
		if v := resp.Header.Get(h); v != "" {
			sec[h] = v
		}
	}

	coldStartS := float64(ttfb) / 1000.0
	recommended := coldStartS*2.0 + 12.0
	return Result{
		URL:                targetURL,
		StatusCode:         resp.StatusCode,
		DNSMS:              dnsMS,
		TLSMS:              tlsMS,
		TTFBMS:             ttfb,
		TotalMS:            totalMS,
		TrialSeconds:       trialSeconds,
		RecommendedBufferS: recommended,
		BufferHealthy:      trialSeconds >= recommended,
		SecurityHeaders:    sec,
	}, nil
}
