# homelab-health

A lightweight CLI tool to check the health of your homelab services.

## Features

- Checks all services concurrently
- 5 second timeout per service
- Colorized terminal output (green = UP, red = DOWN, yellow = TIMEOUT)
- Summary line showing total services UP

## Usage

```bash
go run cmd/main.go -config config.yaml
```

Or build and run:

```bash
go build -o homelab-health ./cmd
./homelab-health -config config.yaml
```

## Config

Create a `config.yaml` file:

```yaml
services:
  - name: Grafana
    url: http://192.168.0.81:3000
  - name: AdGuard
    url: http://192.168.0.84
```

## Output

```
🟢 Grafana      http://192.168.0.81:3000   200      12ms
🔴 AdGuard      http://192.168.0.84        404      8ms
🟡 MyService    http://192.168.0.99        timeout  5.001s

2/3 services UP
```

| Icon | Meaning |
|------|---------|
| 🟢 | HTTP status < 400 |
| 🔴 | HTTP status >= 400 |
| 🟡 | No response within 5s |

## Requirements

- Go 1.21+
