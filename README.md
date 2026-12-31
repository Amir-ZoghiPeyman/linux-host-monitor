<p align="center">
  <img src="docs/images/banner.webp" alt="LHM (Linux Host Monitor) Banner" width="100%" />
</p>

# LHM (Linux Host Monitor)

LHM (Linux Host Monitor) is a lightweight, zero-dependency Go host monitoring service exposing JSON health/metrics endpoints and Prometheus telemetry, paired with Nginx reverse-proxying, `systemd` service/healthcheck units, a Prometheus + Alertmanager + Grafana Docker Compose stack, Ansible deployment playbooks, and GitHub Actions CI.

## Screenshots

### Observability Stack

|                      Grafana Dashboard                       |                     Prometheus Targets                     |                Prometheus Alerts / Rules                 |
| :----------------------------------------------------------: | :--------------------------------------------------------: | :------------------------------------------------------: |
| ![LHM Grafana Dashboard](docs/images/grafana-dashboard.webp) | ![Prometheus Targets](docs/images/prometheus-targets.webp) | ![Prometheus Alerts](docs/images/prometheus-alerts.webp) |

### Host Service & CLI Verification

|                       Systemd & API Health                       |                  Docker Compose & CI                  |
| :--------------------------------------------------------------: | :---------------------------------------------------: |
| ![Terminal Health and Metrics](docs/images/terminal-health.webp) | ![Docker Stack Status](docs/images/docker-stack.webp) |

## Implemented Features

- **Zero-Dependency Go HTTP Service (`cmd/server`, `internal/api`)**:
  - `GET /api/v1/health` — JSON health check (`{"status":"ok"}`)
  - `GET /api/v1/metrics` — JSON snapshot of host, CPU, memory, and root disk metrics
  - `GET /metrics` — Prometheus text exposition (`0.0.4`) with graceful degradation for optional collectors
  - Graceful shutdown on `SIGINT`/`SIGTERM` and explicit HTTP server timeouts
- **Linux Host & Kernel Collectors (`internal/metrics`)**:
  - **Host (`host_uptime_seconds`)**: Hostname and `/proc/uptime`
  - **CPU (`host_cpu_cores`, `host_cpu_load_average`)**: `/proc/cpuinfo` core count and `/proc/loadavg` (`1m`, `5m`, `15m` via `interval` label)
  - **Memory (`host_memory_bytes`)**: `/proc/meminfo` (`total`, `available` via `MemAvailable`, `used`)
  - **Root Filesystem (`host_disk_bytes`)**: `syscall.Statfs` on `/` (isolated via `//go:build unix` so non-Unix unit tests still compile and run cleanly)
  - **Systemd Units (`host_systemd_unit_active`)**: `systemctl is-active` check (defaults to `nginx`, `linux-host-monitor`; configurable via `LHM_SYSTEMD_UNITS`)
  - **Network I/O (`host_net_*`)**: `/proc/net/dev` counters per interface (excluding `lo`, configurable via `LHM_PROC_NET_DEV` or `LHM_PROC_ROOT`)
  - **Block Device Disk I/O (`host_disk_*_total`)**: `/proc/diskstats` counters (excluding `loop*`/`ram*`, 512-byte sector conversion, configurable via `LHM_PROC_DISKSTATS` or `LHM_PROC_ROOT`)
- **Host Integration & Automation (`deploy/`, `scripts/`)**:
  - Hardened `systemd` unit (`deploy/linux-host-monitor.service`) + 5-minute healthcheck `.service`/`.timer` (`scripts/healthcheck.sh`)
  - Nginx reverse proxy (`deploy/nginx.conf`) forwarding `:80` (`/api/` and `= /metrics`) to `127.0.0.1:8080`
  - Ansible playbooks (`deploy/ansible/deploy-lhm.yml`, `deploy-monitoring.yml`) with dedicated non-login `lhm` system user provisioning, centralized `group_vars/all.yml`, and Jinja2 unit template
- **Monitoring Stack (`deploy/monitoring/`)**:
  - Docker Compose stack for Prometheus (`127.0.0.1:9090`), Alertmanager (`127.0.0.1:9093`), and Grafana (`127.0.0.1:3000`)
  - Alerting rules (`deploy/monitoring/alerts.yml`), secret-free `alertmanager.yml` template, and auto-provisioned 11-panel Grafana dashboard (`linux-host-monitor.json`)
- **Container & CI (`Dockerfile`, `.github/workflows/ci.yml`)**:
  - Multi-stage `Dockerfile` (`golang:1.26-alpine` ➔ `alpine:3.21`, non-root `appuser`)
  - GitHub Actions CI (`main` & `dev`) running `go mod verify`, `gofmt -l .`, `go vet ./...`, `go test -race -v ./...`, Linux binary build, and Docker Buildx build

## Quick Start

### 1. Run Tests & Build

```bash
go vet ./...
go test -v ./...
```

On Linux (or CI):

```bash
go test -race -v ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/linux-host-monitor ./cmd/server
./bin/linux-host-monitor
```

> **Windows Note**: Unit tests run natively on Windows (live Linux `/proc` and `Statfs("/")` smoke tests skip automatically). To build or vet the Linux `Statfs` path from Windows, set `GOOS=linux GOARCH=amd64`.

Test the endpoints:

```bash
curl http://127.0.0.1:8080/api/v1/health
curl http://127.0.0.1:8080/api/v1/metrics
curl http://127.0.0.1:8080/metrics
```

### 2. Run Container Image (Standalone)

```bash
docker build -t linux-host-monitor:local .
docker run --rm -p 8080:8080 linux-host-monitor:local
```

### 3. Start the Monitoring Stack (Prometheus + Alertmanager + Grafana)

```bash
cd deploy/monitoring
docker compose up -d
```

- **Grafana:** `http://127.0.0.1:3000` (auto-provisioned Prometheus datasource `PBFA97CFB590B2093` and 11-panel Linux Host Monitor dashboard)
- **Prometheus:** `http://127.0.0.1:9090` (scrapes `host.docker.internal:80/metrics`, loads `deploy/monitoring/alerts.yml`, and forwards firing alerts to Alertmanager)
- **Alertmanager:** `http://127.0.0.1:9093` (uses `deploy/monitoring/alertmanager.yml`)

> Ensure the LHM service and Nginx reverse proxy on `:80` are running on the host so Prometheus can scrape `host.docker.internal:80/metrics`.

### 4. Deploy via Ansible (Linux Target)

```bash
cd deploy/ansible
ansible-playbook -i inventory.ini deploy-lhm.yml --syntax-check
ansible-playbook -i inventory.ini deploy-lhm.yml --check --diff
ansible-playbook -i inventory.ini deploy-lhm.yml
ansible-playbook -i inventory.ini deploy-monitoring.yml
```

## Configuration (Environment Variables)

| Variable | Default | Purpose | Source |
| :--- | :--- | :--- | :--- |
| `LISTEN_ADDR` | `127.0.0.1:8080` | HTTP server bind address | `cmd/server/main.go` |
| `LHM_SYSTEMD_UNITS` | `nginx,linux-host-monitor` | Comma-separated systemd units checked for `/metrics` | `internal/api/config.go` |
| `LHM_PROC_ROOT` | `/proc` | Base procfs directory used by all `/proc` collectors | `internal/metrics/proc.go` |
| `LHM_PROC_NET_DEV` | `<LHM_PROC_ROOT>/net/dev` | Optional direct override path for network interface stats | `internal/metrics/network.go` |
| `LHM_PROC_DISKSTATS` | `<LHM_PROC_ROOT>/diskstats` | Optional direct override path for block device I/O stats | `internal/metrics/diskstats.go` |

## Metrics Contract (`/metrics`)

### Core & Systemd Metrics
- `host_uptime_seconds{hostname="..."}` (gauge)
- `host_cpu_cores` (gauge)
- `host_cpu_load_average{interval="1m"|"5m"|"15m"}` (gauge)
- `host_memory_bytes{type="total"|"available"|"used"}` (gauge)
- `host_disk_bytes{mount="/",type="total"|"available"|"used"}` (gauge)
- `host_systemd_unit_active{unit="..."}` (gauge, `1` = active, `0` = inactive)

### Network I/O (`host_net_*`)
- `host_net_receive_bytes_total{device="..."}` (counter)
- `host_net_transmit_bytes_total{device="..."}` (counter)
- `host_net_receive_drops_total{device="..."}` (counter)
- `host_net_transmit_drops_total{device="..."}` (counter)

### Block Device Disk I/O (`host_disk_*`)
- `host_disk_read_bytes_total{device="..."}` (counter)
- `host_disk_write_bytes_total{device="..."}` (counter)
- `host_disk_io_time_seconds_total{device="..."}` (counter)

### Example PromQL Queries
- Network RX rate: `sum by (device) (rate(host_net_receive_bytes_total[1m]))`
- Network TX rate: `sum by (device) (rate(host_net_transmit_bytes_total[1m]))`
- Network TX drops (5m): `sum by (device) (increase(host_net_transmit_drops_total[5m]))`
- Disk read throughput: `sum by (device) (rate(host_disk_read_bytes_total[1m]))`
- Disk write throughput: `sum by (device) (rate(host_disk_write_bytes_total[1m]))`
- Disk I/O time rate: `sum by (device) (rate(host_disk_io_time_seconds_total[1m]))`

## Alerts Included (`deploy/monitoring/alerts.yml`)

- `HostMonitorTargetDown` — Target unreachable (`up{job="linux-host-monitor"} == 0` for `1m`)
- `HighCpuLoadAverage5m` — 5m load average (`interval="5m"`) > `4` for `5m`
- `LowAvailableMemory` — Available memory < `1 GiB` for `5m`
- `HighRootDiskUsage` — Root filesystem usage > `85%` for `10m`
- `SystemdUnitInactive` — Tracked systemd unit inactive for `1m`
- `HostNetTransmitDropsSpike` — Network interface transmit packet drops (`increase(...[5m]) > 0` for `2m`)

## Project Structure

```text
.
├── cmd/server/                   # HTTP entrypoint, timeouts & graceful shutdown
├── internal/
│   ├── api/                      # REST/Prometheus handlers, Collector DI, env config & tests
│   └── metrics/                  # /proc resolver, Statfs (unix/non-unix), systemd, network & diskstats
├── deploy/
│   ├── ansible/                  # Playbooks, inventory, group_vars & systemd Jinja2 template
│   ├── monitoring/               # Docker Compose, Prometheus, Alertmanager, alerts & Grafana provisioning
│   ├── linux-host-monitor*.{service,timer}
│   └── nginx.conf                # Nginx reverse proxy (:80 -> 127.0.0.1:8080)
├── scripts/healthcheck.sh        # Periodic systemd & HTTP health check script
├── docs/
│   ├── PROJECT_CONTEXT.md        # Persistent architecture, status & engineering context
│   ├── incidents/README.md       # Incident playbooks & postmortem notes
│   └── images/                   # Screenshots & banner
├── .github/workflows/ci.yml      # GitHub Actions CI pipeline (main & dev)
└── Dockerfile                    # Multi-stage Alpine container build
```

## Planned Roadmap (Optional Future Enhancements)

- **External Alertmanager Notification Integration**: Wire local/secret-injected Slack, Telegram, or email receivers without committing tokens.
- **JSON API Parity (`/api/v1/metrics`)**: Optionally include `systemd`, `network`, and `diskstats` snapshots alongside core host metrics.
- **Healthcheck Path Parameterization & `govulncheck`**: Parameterize `scripts/healthcheck.sh` install paths via Ansible and add `govulncheck` to CI.

## Further Documentation

- [Project Architecture & Engineering Context](docs/PROJECT_CONTEXT.md)
- [Incident Playbooks & Troubleshooting Notes](docs/incidents/README.md)
