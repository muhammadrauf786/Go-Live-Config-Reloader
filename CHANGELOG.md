# Changelog

## [0.1.0] - 2026-12-27

Initial public release, published 2026-12-27.

Repository created: 2026-08-02. First commit committer date: 2026-05-05, which predates repository creation and is labelled here for honesty, not as the release date.

### Added

- JSON config live reload in Go: ModTime polling on a ticker, atomic.Pointer snapshot publication, broken JSON fallback keeping the previous config
- One test covering initial load, live update, and malformed JSON fallback, read during the professional publishing check; Go was unavailable there so it was not executed
- Professional README and community files, with verified limitations including no validation, empty object zeroing, unknown field typos, double Stop panic, zero interval panic, and mutable shared pointer
