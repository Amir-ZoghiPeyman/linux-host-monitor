# Linux Host Monitor

A lightweight, zero-dependency HTTP monitoring API built in Go for Linux hosts, managed via `systemd`, fronted by `Nginx` as a reverse proxy, and verified with a Bash healthcheck script.

## Architecture

```text
Client ──▶ Nginx (:80) ──▶ Go HTTP API (127.0.0.1:8080) ──▶ /proc & statfs
                                  │
                              systemd
```

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/v1/health` | Service health check (`{"status":"ok"}`) |
| `GET` | `/api/v1/metrics` | Host, CPU load/cores, memory (`MemAvailable`), and root disk metrics |

## Project Structure

```text
.
├── cmd/server/main.go             # HTTP server with graceful shutdown
├── internal/api/handlers.go       # REST handlers
├── internal/metrics/              # /proc and syscall.Statfs collectors
│   ├── cpu.go
│   ├── disk.go
│   ├── host.go
│   └── memory.go
├── deploy/
│   ├── linux-host-monitor.service # systemd unit file
│   └── nginx.conf                 # Nginx reverse proxy config
└── scripts/
    └── healthcheck.sh             # Service & HTTP healthcheck script
```

## Quick Start

### Build & Run Locally

```bash
go vet ./...
go build -o bin/linux-host-monitor ./cmd/server
./bin/linux-host-monitor
```

### Deploy with systemd

```bash
sudo mkdir -p /opt/linux-host-monitor
sudo cp bin/linux-host-monitor /opt/linux-host-monitor/linux-host-monitor
sudo cp deploy/linux-host-monitor.service /etc/systemd/system/linux-host-monitor.service
sudo systemctl daemon-reload
sudo systemctl enable --now linux-host-monitor
```

### Configure Nginx Reverse Proxy

```bash
sudo cp deploy/nginx.conf /etc/nginx/sites-available/linux-host-monitor
sudo ln -sf /etc/nginx/sites-available/linux-host-monitor /etc/nginx/sites-enabled/linux-host-monitor
sudo nginx -t && sudo systemctl reload nginx
```

### Health Check

```bash
./scripts/healthcheck.sh
```