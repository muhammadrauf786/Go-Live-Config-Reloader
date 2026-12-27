## What changed

## How tested

- [ ] `go test ./reloader/... -v` passes
- [ ] `go test -race ./reloader/...` passes for concurrency changes
- [ ] Edge cases considered: empty object, unknown fields, negative values, double Stop, zero interval, deleted file, older timestamp restore

## Checklist

- [ ] Reload failure keeps the previous configuration live
- [ ] No config values in logs
- [ ] Limitations stay honest in README
