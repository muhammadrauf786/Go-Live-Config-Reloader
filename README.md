# Go Custom Config Reloader

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a lightweight **Live Configuration Reloader** in Go. High-availability AI microservices cannot be taken offline just to update an API key, timeout value, or feature flag. This module monitors a JSON configuration file for modifications and updates the running application state instantly using `sync/atomic.Pointer` for lock-free, high-performance reads.

> **White-Hat Educational Disclaimer:** This tool is for educational purposes. All code is ethical and explicitly compliant with GitHub's Terms of Service and Community Guidelines.

## Features
- **Zero-Downtime Reloads:** Automatically detects file changes via polling and swaps the active configuration.
- **Lock-Free Reads:** Uses `atomic.Pointer` to ensure that hot paths reading the config are not blocked by a Mutex.
- **Fail-Safe Design:** If the new configuration file contains invalid JSON (e.g. during a partial write), the reloader logs an error and safely retains the last known-good configuration.

## Setup & Testing
This project requires Go 1.20+.

```bash
# Run tests
go test ./reloader/... -v
```

## License
MIT License. See the `LICENSE` file for details.
