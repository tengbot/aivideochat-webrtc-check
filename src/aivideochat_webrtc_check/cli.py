"""Zero-dependency HTTPS and WebRTC cold-start trial buffer checker."""

import argparse
import json
import ssl
import time
import urllib.request
from typing import Dict, Any


DEFAULT_URL = "https://aivideochat.im/"


def evaluate_trial_buffer(ttfb_ms: float, trial_seconds: int = 40, estimated_ice_s: float = 13.0) -> Dict[str, Any]:
    """Compare expected connect time (TTFB + ICE/first-frame warmup) with free trial length."""
    total_connect_s = round((ttfb_ms / 1000.0) + estimated_ice_s, 2)
    usable_s = round(max(0.0, trial_seconds - total_connect_s), 2)
    return {
        "trial_seconds": trial_seconds,
        "estimated_connect_seconds": total_connect_s,
        "estimated_usable_seconds": usable_s,
        "passes_buffer": usable_s >= 15.0,
    }


def probe_url(url: str = DEFAULT_URL, timeout: float = 10.0, trial_seconds: int = 40) -> Dict[str, Any]:
    ctx = ssl.create_default_context()
    req = urllib.request.Request(url, headers={"User-Agent": "aivideochat-webrtc-check/1.0"})
    t0 = time.monotonic()
    with urllib.request.urlopen(req, timeout=timeout, context=ctx) as resp:
        resp.read(4096)
        ttfb_ms = round((time.monotonic() - t0) * 1000.0, 1)
        headers = {k.lower(): v for k, v in resp.headers.items()}
        return {
            "url": url,
            "status": resp.status,
            "ttfb_ms": ttfb_ms,
            "https": url.lower().startswith("https://"),
            "hsts": "strict-transport-security" in headers,
            "permissions_policy": headers.get("permissions-policy", ""),
            "buffer": evaluate_trial_buffer(ttfb_ms, trial_seconds=trial_seconds),
        }


def main() -> int:
    parser = argparse.ArgumentParser(description="Check HTTPS latency and WebRTC trial buffer.")
    parser.add_argument("--url", default=DEFAULT_URL, help="Target HTTPS endpoint")
    parser.add_argument("--trial-seconds", type=int, default=40, help="Configured free trial duration")
    parser.add_argument("--timeout", type=float, default=10.0, help="HTTP timeout in seconds")
    parser.add_argument("--json", action="store_true", help="Print JSON output")
    args = parser.parse_args()

    result = probe_url(args.url, timeout=args.timeout, trial_seconds=args.trial_seconds)
    if args.json:
        print(json.dumps(result, indent=2))
    else:
        b = result["buffer"]
        print(
            f"[{result['status']}] {result['url']} ttfb={result['ttfb_ms']}ms "
            f"usable={b['estimated_usable_seconds']}s/{b['trial_seconds']}s "
            f"ok={b['passes_buffer']}"
        )
    return 0 if result["status"] < 400 else 1


if __name__ == "__main__":
    raise SystemExit(main())
