package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	webrtccheck "github.com/tengbot/aivideochat-webrtc-check"
)

func main() {
	urlFlag := flag.String("url", "https://aivideochat.im/", "Target URL to inspect")
	trialFlag := flag.Float64("trial-seconds", 40, "Expected preview/trial buffer in seconds")
	asJSON := flag.Bool("json", false, "Output JSON")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	res, err := webrtccheck.Check(ctx, *urlFlag, *trialFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
		return
	}
	fmt.Printf("URL: %s\nStatus: %d\nDNS: %dms  TLS: %dms  TTFB: %dms  Total: %dms\nTrial: %.1fs  Recommended min buffer: %.1fs  Healthy: %v\n",
		res.URL, res.StatusCode, res.DNSMS, res.TLSMS, res.TTFBMS, res.TotalMS, res.TrialSeconds, res.RecommendedBufferS, res.BufferHealthy)
}
