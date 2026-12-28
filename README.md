# aivideochat-webrtc-check

Zero-dependency Python CLI to measure HTTPS cold-start latency, inspect browser security headers, and estimate whether a free trial duration comfortably exceeds real-world connect time for live WebRTC AI video chat apps such as [AI Video Chat](https://aivideochat.im/).

## Install

```bash
pip install aivideochat-webrtc-check
```

## Usage

```bash
# Check default HTTPS endpoint and trial buffer against 40s target
aivideochat-webrtc-check --url https://aivideochat.im/ --trial-seconds 40

# Output JSON for CI monitoring
aivideochat-webrtc-check --url https://aivideochat.im/ --json
```

## Trial Buffer Rule of Thumb

Live AI video chat sessions need time for TLS handshake, WebRTC ICE negotiation, and first-frame warmup. If your free preview timer is shorter than your median cold-start latency, visitors drop before seeing a single speaking frame.

## License

MIT
