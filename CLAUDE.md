# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Build
go build ./...

# Run
go run cmd/main.go

# Test
go test ./...

# Test single package
go test oot.me/homelab-health/internal/config

# Add dependency
go get <package>
```

## Architecture

This is a homelab service health checker. The intended flow:

1. **`internal/config`** — loads a YAML config file via `io.Reader`, parses it into `[]Service` (each with `Name` and `Url`)
2. **`internal/checker`** — performs HTTP GET against each service with a 30s timeout; returns `[]CheckedResult` where `Status` is the raw HTTP code as string (e.g. `"200"`, `"404"`) or `"timeout"` if no response
3. **`internal/formatter`** — accepts `[]CheckedResult`, returns a colored string (no printing); green=200, yellow=timeout, red=anything else
4. **`cmd/main.go`** — entry point, wires config loading → health checking → formatting → print (not yet implemented)

## YAML Config Format

```yaml
services:
  - name: my-service
    url: http://192.168.1.10:8080
```

## Dependencies

- `gopkg.in/yaml.v3` — YAML parsing
- `github.com/fatih/color` — colored terminal output
