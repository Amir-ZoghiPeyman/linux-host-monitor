<p align="center">
  <img src="docs/images/banner.webp" alt="LHM (Linux Host Monitor) Banner" width="100%" />
</p>

# LHM

LHM (Linux Host Monitor) is a lightweight Go-based host monitoring service exposing system health and Prometheus metrics, paired with a ready-to-use Prometheus + Grafana observability stack, systemd monitoring, Docker support, and GitHub Actions CI.

## Screenshots

### Observability Stack

|                      Grafana Dashboard                       |                     Prometheus Targets                     |                Prometheus Alerts / Rules                 |
| :----------------------------------------------------------: | :--------------------------------------------------------: | :------------------------------------------------------: |
| ![LHM Grafana Dashboard](docs/images/grafana-dashboard.webp) | ![Prometheus Targets](docs/images/prometheus-targets.webp) | ![Prometheus Alerts](docs/images/prometheus-alerts.webp) |

### Host Service & CLI Verification

|                       Systemd & API Health                       |                  Docker Compose & CI                  |
| :--------------------------------------------------------------: | :---------------------------------------------------: |
| ![Terminal Health and Metrics](docs/images/terminal-health.webp) | ![Docker Stack Status](docs/images/docker-stack.webp) |

## Features

- **HTTP API:**
  - `GET /api/v1/health` — JSON health check endpoint
  - `GET /api/v1/metrics` — JSON host metrics snapshot
  - `GET /metrics` — Prometheus-compatible metrics endpoint
- **Host & Systemd Metrics:**
  - Uptime (`host_uptime_seconds`)
  - CPU cores & load averages (`host_cpu_cores`, `host_cpu_load_average`)
  - Memory usage (`host_memory_bytes`)
  - Root disk usage (`host_disk_bytes`)
  - Systemd unit status (`host_systemd_unit_active` for `nginx`, `linux-host-monitor`)
- **Monitoring Stack (Docker Compose):**
  - Prometheus scraping & alerting rules (`deploy/monitoring/alerts.yml`)
  - Auto-provisioned Grafana dashboard (`linux-host-monitor.json`)
- **Containerized Build:** Multi-stage `Dockerfile` (Go 1.26 / Alpine 3.21, non-root user)
- **Automated Testing & CI:** Unit tests with `httptest`, race detector, and Docker build verification via GitHub Actions

## Quick Start

### 1. Run Locally (Go)

```bash
go test -race ./...
go build -o bin/linux-host-monitor ./cmd/server
./bin/linux-host-monitor
```

Test the endpoints:

```bash
curl http://127.0.0.1:8080/api/v1/health
curl http://127.0.0.1:8080/metrics
```

### 2. Run with Docker

```bash
docker build -t linux-host-monitor:local .
docker run --rm -p 8080:8080 linux-host-monitor:local
```

### 3. Start the Monitoring Stack (Prometheus + Grafana)

```bash
cd deploy/monitoring
docker compose up -d
```

- **Grafana:** `http://127.0.0.1:3000` (includes the pre-provisioned Linux Host Monitor dashboard)
- **Prometheus:** Configured with alert rules from `deploy/monitoring/alerts.yml`

To also run the Go service inside Compose (optional profile):

```bash
docker compose --profile app up -d
```

## Project Structure

```text
.
├── cmd/server/                  # Application entrypoint
├── internal/
│   ├── api/                     # HTTP handlers, Prometheus exporter & tests
│   └── metrics/                 # Host, CPU, memory, disk & systemd collectors
├── deploy/monitoring/           # Docker Compose, Prometheus, alerts & Grafana provisioning
├── .github/workflows/ci.yml     # GitHub Actions CI pipeline
└── Dockerfile                   # Multi-stage container build
```

## Alerts Included

- `HostMonitorTargetDown` — Target unreachable for > 1m
- `HighCpuLoadAverage5m` — 5m load average > 4 for 5m
- `LowAvailableMemory` — Available memory < 1 GiB for 5m
- `HighRootDiskUsage` — Root filesystem usage > 85% for 10m
- `SystemdUnitInactive` — Tracked systemd unit is inactive for 1m

## Metrics Contract & Network I/O

Exposed Prometheus metrics on `/metrics` (default listen address `127.0.0.1:8080`, configurable via `LISTEN_ADDR`):

- `host_net_receive_bytes_total{device="..."}` (counter)
- `host_net_transmit_bytes_total{device="..."}` (counter)
- `host_net_receive_drops_total{device="..."}` (counter)
- `host_net_transmit_drops_total{device="..."}` (counter)

### Example PromQL / Grafana Queries

- RX rate: `sum by (device) (rate(host_net_receive_bytes_total[1m]))`
- TX rate: `sum by (device) (rate(host_net_transmit_bytes_total[1m]))`
- TX drops (5m): `increase(host_net_transmit_drops_total[5m])`
