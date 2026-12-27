# Go Live Config Reloader: Hot Reload JSON with atomic.Pointer

A lightweight Go library that polls a JSON configuration file for changes and publishes each new version through an atomic pointer, so a running service picks up new values without a restart and readers never take a mutex. Broken JSON keeps the previous configuration live.

Full write-up: https://muhammadrauf.com/go-live-config-reload-atomic-pointer/

## Features

- Zero-downtime reloads: a ticker polls the file modification time and swaps in new values when it advances
- Lock-free reads: Get is a single atomic.Pointer load, safe for concurrent goroutines on the hot path
- Fail-safe parsing: malformed JSON is logged and the last known-good configuration stays live, with a retry on the next poll
- Fixed schema: api_key, max_retries, and timeout_ms, decoded with encoding/json
- Standard library only, Go 1.20 or newer for the generic atomic.Pointer type
- Reload logs include the file path, never the configuration values

## Installation

```bash
git clone https://github.com/muhammadrauf786/Go-Live-Config-Reloader.git
cd Go-Live-Config-Reloader
go test ./reloader/... -v
```

The module name in go.mod is the local name config_reloader, so import it as config_reloader/reloader inside this repository or a vendored copy. It is not a go-gettable public module path as published.

## Usage

```go
manager, err := reloader.NewConfigManager("config.json", 5*time.Second)
if err != nil {
    log.Fatalf("initial config load failed: %v", err)
}
defer manager.Stop()

cfg := manager.Get()
log.Printf("retries=%d timeout_ms=%d", cfg.MaxRetries, cfg.TimeoutMS)
// Call manager.Get() fresh for each request.
// Never cache the pointer, and never mutate the returned struct.
```

Sample config.json:

```json
{
  "api_key": "initial_key_123",
  "max_retries": 3,
  "timeout_ms": 5000
}
```

The shipped api_key value is a placeholder. Never commit a real key, and keep the live file permissions tight: whoever can write the file controls the process behaviour.

## Testing

```bash
go test ./reloader/... -v
```

One test covers initial load, live update within about two poll intervals, and broken JSON fallback keeping the previous value. It was read during the professional publishing check on 2026-12-27 but not executed there because Go was unavailable in that environment.

## Limitations

- No validation: an empty JSON object is accepted and zeroes every field, negative retries and timeouts are accepted, an empty api_key is accepted
- Unknown fields are ignored, so a typo like timout_ms reloads successfully with a zero timeout instead of failing
- Modification time polling can miss changes restored with an older or equal timestamp, including some symlink swap deployments
- Stop called twice panics on closing an already closed channel, and Stop does not wait for the poller to exit
- A zero or negative poll interval panics inside the polling goroutine after the constructor returns success
- Get returns the shared mutable pointer: a caller that mutates it changes the live config for every reader
- Caching the returned pointer defeats reloads for that caller: call Get fresh per request
- Initial load failure returns an error with no manager and no retry, unlike later failures which keep the previous config
- A deleted file after startup logs an error every poll with no backoff, and there is no change callback, version counter, or rejected-reload metric
- No fsnotify, no debounce, no strict decoding, no secret management: file permissions and the rendering tool are your security boundary

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE). Copyright holder as stated in the LICENSE file.

Maintainer: Muhammad Rauf. Related work: https://muhammadrauf.com/ai-solutions/
