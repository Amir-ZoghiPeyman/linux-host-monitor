# LHM (Linux Host Monitor) — Persistent Project Context

> **Primary Source of Truth Notice**: The Go source code (`cmd/`, `internal/`), deployment manifests (`deploy/`, `scripts/`, `Dockerfile`), and CI configuration (`.github/workflows/ci.yml`) are the authoritative truth for what is currently implemented.

- **Repository / Go Module**: `github.com/Amir-ZoghiPeyman/linux-host-monitor`
- **Go Directive / Dependencies**: `go 1.26.8` (`go.mod`), zero external Go module dependencies (pure Go standard library)
- **Active Local Workstation Toolchain**: `go1.27.4 windows/amd64` (verified; cross-compiles to `GOOS=linux GOARCH=amd64`)
- **Git Branching Strategy**:
  - `dev`: Active development & integration branch (branched from commit `174f6c3` plus current improvements).
  - `main`: Release branch (reset locally to `5fc2735` until releases are merged from `dev`).

---

## A. Project Overview

### Purpose & Objectives
**LHM (`linux-host-monitor`)** is a lightweight, zero-dependency Linux host telemetry service written in Go. It collects core OS metrics directly from Linux `/proc` pseudo-files, `statfs` syscalls, and `systemd` unit checks, exposing both a JSON REST API and a Prometheus exposition endpoint, paired with Nginx reverse-proxying, `systemd` service/healthcheck units, Docker Compose observability (Prometheus + Alertmanager + Grafana), and Ansible deployment automation.

### Dual Project Goals
1. **Production-Oriented Engineering Learning**: Deep mastery of Go HTTP servers, graceful shutdown, Linux `/proc` and syscall internals, Prometheus metric modeling, Alertmanager routing, `systemd` hardening, Nginx proxying, Docker observability, and idempotent Ansible automation.
2. **Portfolio & Interview Readiness**: Demonstrate clean layered architecture, stdlib-first pragmatism, resilient telemetry collection, cross-OS unit testing, CI pipelines, and documented incident troubleshooting.

### Current Development Stage
- **Active Development (`dev`)**: Core Go HTTP API (`/api/v1/health`, `/api/v1/metrics`, `/metrics`), all collectors (`host`, `cpu`, `memory`, `disk`, `systemd`, `network`, `diskstats`) wired to `LHM_PROC_ROOT` with cross-OS `disk_unix.go`/`disk_other.go` isolation, table-driven unit tests, Nginx reverse proxy, `systemd` service & healthcheck timer, multi-stage `Dockerfile`, GitHub Actions CI (`gofmt`, `go vet`, `go test -race`, binary & Docker build on `main` & `dev`), Prometheus + Alertmanager + Grafana 11-panel dashboard, and Ansible playbooks with dedicated `lhm` system user support.

---

## B. Technology Stack

| Layer | Technology | Version / Spec | Responsibility in LHM |
| :--- | :--- | :--- | :--- |
| **Backend Service** | Go Standard Library (`net/http`, `os`, `os/exec`, `bufio`, `syscall`, `encoding/json`, `context`) | `go 1.26.8` in `go.mod` | HTTP server, graceful shutdown, `/proc` & `statfs` collectors, JSON & Prometheus exposition, unit tests |
| **Reverse Proxy** | Nginx | Linux host package (`default_server` on `:80`) | Exposes `/api/` and `/metrics` on port `80` while keeping Go daemon bound to loopback `127.0.0.1:8080` |
| **Process & Periodic Checks** | `systemd` + Bash (`scripts/healthcheck.sh`) | `systemd` service + timer | Runs LHM daemon with privilege hardening and executes 5-minute healthchecks |
| **Observability Stack** | Prometheus, Alertmanager & Grafana via Docker Compose | `prom/prometheus:latest`, `prom/alertmanager:latest`, `grafana/grafana:latest` | Scrapes `/metrics` via `host.docker.internal:80`, evaluates alert rules, routes alerts, renders 11-panel dashboard |
| **Automation** | Ansible | Playbooks + Jinja2 (`deploy/ansible/`) | Provisions dedicated `lhm` user, deploys compiled binary, renders `systemd` unit, deploys monitoring stack |
| **Containerization** | Docker multi-stage build | `golang:1.26-alpine` ➔ `alpine:3.21` | Builds static `CGO_ENABLED=0` Linux binary and runs as non-root `appuser` (UID `10001`) |
| **CI/CD** | GitHub Actions | `.github/workflows/ci.yml` | Runs `go mod verify`, `gofmt -l .`, `go vet`, `go test -race -v`, `go build`, and Docker Buildx verification on `main` & `dev` |

---

## C. Architecture

### High-Level System & Deployment Topology

```mermaid
flowchart LR
    subgraph Host ["Linux Host OS"]
        Proc[("/proc & / Filesystem")]
        Systemd["systemd (nginx, lhm units)"]
        App["LHM Go Binary (127.0.0.1:8080)"]
        Nginx["Nginx Reverse Proxy (:80)"]
        Timer["systemd Healthcheck Timer (5m)"]
    end

    subgraph Compose ["Docker Compose Stack (deploy/monitoring)"]
        Prom["Prometheus (127.0.0.1:9090)"]
        AM["Alertmanager (127.0.0.1:9093)"]
        Graf["Grafana (127.0.0.1:3000)"]
    end

    Proc -->|"Read-only /proc & Statfs"| App
    Systemd -->|"systemctl is-active"| App
    Nginx -->|"proxy_pass /api/ & /metrics"| App
    Timer -->|"scripts/healthcheck.sh -> :80/api/v1/health"| Nginx
    Prom -->|"Scrape host.docker.internal:80/metrics (15s)"| Nginx
    Prom -->|"Firing alerts"| AM
    Graf -->|"PromQL queries (http://prometheus:9090)"| Prom
```

### Go Application Layers & Request Lifecycle

1. **`cmd/server/main.go`**:
   - Reads `LISTEN_ADDR` (default `127.0.0.1:8080`), mounts `/api/v1/health`, `/api/v1/metrics`, `/metrics`, configures explicit HTTP timeouts (`5s`/`10s`/`10s`/`60s`), and handles `SIGINT`/`SIGTERM` graceful shutdown (`5s` deadline).
2. **`internal/api/`**:
   - `handler.go`: `HealthHandler`, `MetricsHandler`, `NewMetricsHandler(Collector)`, and `Collector` dependency struct (defaults to `internal/metrics` functions). Marshals JSON before writing headers and logs any write errors.
   - `prometheus.go`: `PrometheusMetricsHandler` and `NewPrometheusMetricsHandler(Collector)` emitting Prometheus text exposition (`0.0.4`). Core collectors (`Host`, `CPU`, `Memory`, `Disk`) fail fast with `500`; optional collectors (`SystemdUnits`, `Network`, `DiskIO`) degrade gracefully.
   - `config.go`: `systemdUnitsFromEnv()` (`LHM_SYSTEMD_UNITS`, default `nginx,linux-host-monitor`) and `procRootFromEnv()` (delegates to `metrics.ProcRoot()`).
3. **`internal/metrics/`**:
   - `proc.go`: `ProcRoot()` (`LHM_PROC_ROOT`, default `/proc`) and `procFilePath(overrideEnv, parts...)`.
   - `host.go`, `cpu.go`, `memory.go`, `network.go`, `diskstats.go`: Read `/proc` files resolved via `procFilePath` with `uint64` overflow/underflow guards and explicit error checking.
   - `disk.go`, `disk_unix.go`, `disk_other.go`: Isolates `syscall.Statfs` (`//go:build unix`) from non-Unix stubs (`errors.ErrUnsupported`) while sharing `collectDisk` clamping logic.
   - `systemd.go`: `CollectSystemdUnits` (`exec.CommandContext` running `systemctl is-active <unit>` with `2s` timeout).

---

## D. Repository Structure

| Path | Responsibility |
| :--- | :--- |
| `cmd/server/main.go` | HTTP entrypoint, timeouts & graceful shutdown |
| `internal/api/` | HTTP handlers, `Collector` injection, Prometheus exporter, env config & HTTP tests |
| `internal/metrics/` | `/proc` resolver (`proc.go`), OS collectors (`host`, `cpu`, `memory`, `disk*`, `systemd`, `network`, `diskstats`) & unit tests |
| `deploy/` | `nginx.conf`, `linux-host-monitor.service`, healthcheck `.service`/`.timer` |
| `deploy/ansible/` | Playbooks (`deploy-lhm.yml`, `deploy-monitoring.yml`), `inventory.ini`, `group_vars/all.yml`, Jinja2 template |
| `deploy/monitoring/` | `docker-compose.yml`, `prometheus.yml`, `alerts.yml`, `alertmanager.yml`, Grafana datasource & 11-panel dashboard JSON |
| `scripts/healthcheck.sh` | Periodic systemd & HTTP health check script |
| `.github/workflows/ci.yml` | CI (`go mod verify`, `gofmt -l .`, `go vet`, `go test -race`, Linux binary build & Docker Buildx) |
| `.gitignore` & `.gitattributes` | Excludes build/test/secret/temp artifacts and enforces LF line endings |
| `Dockerfile` & `.dockerignore` | Multi-stage Alpine container build (`appuser`, UID `10001`) |
| `docs/PROJECT_CONTEXT.md` & `docs/incidents/README.md` | Persistent architecture context & operational incident playbooks |

---

## E. Current Implementation Status

### Implemented & Verified
- **Go HTTP API & Collectors**: All core (`host`, `cpu`, `memory`, `disk`), `systemd`, network I/O (`host_net_*`), and disk I/O (`host_disk_*_total`) collectors, `LHM_PROC_ROOT` wiring, `uint64` overflow checks, cross-OS `disk_unix.go`/`disk_other.go` build tags, and `Collector` injection in `internal/api`.
- **Unit Tests**: Deterministic table-driven tests across `internal/api` and `internal/metrics` running natively on both Windows and Linux (`t.TempDir()`, `t.Setenv()`, `httptest`), plus live `/proc` and `Statfs("/")` smoke tests guarded for Linux (`runtime.GOOS == "linux"`).
- **Monitoring & Alerting (`deploy/monitoring/`)**:
  - `alerts.yml`: 6 alerts (`HostMonitorTargetDown`, `HighCpuLoadAverage5m` fixed to `interval="5m"`, `LowAvailableMemory`, `HighRootDiskUsage`, `SystemdUnitInactive`, `HostNetTransmitDropsSpike`).
  - `alertmanager.yml` + `alertmanager` Compose service (`127.0.0.1:9093`) + `alerting:` config in `prometheus.yml` (secret-free default receiver).
  - Grafana `datasources/prometheus.yml` pinned to `uid: PBFA97CFB590B2093` and `linux-host-monitor.json` (`version: 2`) expanded to 11 panels (adding `Systemd Units Status`, `Network Throughput`, `Network Packet Drops`, `Disk I/O Throughput`, `Disk I/O Time Rate`).
- **Ansible & CI**: `deploy/ansible/` provisions a dedicated non-login `lhm` system user/group (`lhm_manage_user: true`); CI checks `gofmt -l .` and triggers on `main` and `dev`.

### Remaining Optional Improvements / Partial Items
1. **JSON `/api/v1/metrics` Parity**: `MetricsHandler` returns `Host`, `CPU`, `Memory`, `Disk` (does not include `SystemdUnits`, `Network`, or `DiskIO`).
2. **External Alertmanager Notification Channel**: `alertmanager.yml` defines a safe `"default"` placeholder receiver; real Slack/Telegram/email webhooks should be supplied outside Git (e.g., untracked override/secret injection).
3. **Hardcoded Paths in Healthcheck Unit / Ansible Repo Path**: `deploy/linux-host-monitor-healthcheck.service` and `lhm_repo_dir` in `deploy/ansible/group_vars/all.yml` use `/home/amir/projects/linux-host-monitor`; `deploy/linux-host-monitor.service` (non-Ansible standalone sample) retains `User=amir`.
4. **Live Linux Verification Pending**: `-race` tests, Docker Compose startup (`promtool` / Alertmanager / Grafana), `systemd`, Nginx, and Ansible runs require a Linux host or CI runner after pushing `dev`.

---

## F. Development Environment & Verification Commands

### Verified Locally on Windows (`go1.27.4 windows/amd64`)
```powershell
gofmt -w cmd internal
go vet ./...
go test -v ./...

# Cross-check Linux compilation (disk_unix.go)
$env:GOOS="linux"; $env:GOARCH="amd64"
go vet ./...
go build -o NUL ./cmd/server
Remove-Item Env:GOOS; Remove-Item Env:GOARCH
```

### Linux Host / CI Verification Commands
```bash
# Go verification (matches .github/workflows/ci.yml)
go mod verify
gofmt -l .
go vet ./...
go test -race -v ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/linux-host-monitor ./cmd/server

# Docker & monitoring stack validation (deploy/monitoring/)
cd deploy/monitoring
docker compose config
docker compose up -d
```

### Host Runtime & Ansible Commands (Verify on Linux Host)
```bash
systemctl status linux-host-monitor.service --no-pager -l
curl -i http://127.0.0.1:8080/api/v1/health
curl -i http://127.0.0.1/api/v1/health
curl -s http://127.0.0.1:8080/metrics | grep -E '^host_(net|disk)_'
journalctl -u linux-host-monitor.service -n 30 --no-pager

# Ansible dry-run & execution (inside deploy/ansible/)
ansible-playbook -i inventory.ini deploy-lhm.yml --syntax-check
ansible-playbook -i inventory.ini deploy-lhm.yml --check --diff
ansible-playbook -i inventory.ini deploy-lhm.yml
ansible-playbook -i inventory.ini deploy-monitoring.yml
```

---

## G. Historical Context & Past Engineering Decisions

1. **Docker Swarm Abandonment ➔ Return to Docker Compose**: Swarm attempts failed due to GHCR registry `denied` errors; cluster state was reset back to Docker Compose.
2. **Port `8000` `502 Bad Gateway` Triage**: `502` errors on port `8000` belonged to a separate proxy/service on the host, while LHM stayed healthy on `127.0.0.1:8080`.
3. **Host Directory & Privilege Separation**: Preserved `/etc`, `/var`, `/opt/linux-host-monitor`, and loopback-only binding (`127.0.0.1:8080`) behind Nginx `:80`.
4. **`MemAvailable` & `uint64` Arithmetic**: Chose `MemAvailable` over `MemFree` for realistic memory pressure and guarded KiB/sector multiplications and subtractions against overflow/underflow.
5. **Prometheus Crash Fix (`d5f5ad7`) & Follow-up Label Fix**: Deduplicated `rules:` keys in `alerts.yml` (which originally left a `period="5m"` typo, later fixed to `interval="5m"`).
6. **Git Branching Pivot (`dev` + `main`)**: Created `dev` from `174f6c3` for active engineering and reset `main` locally to `5fc2735` so `main` receives release merges only.

---

## H. Learning Context (Concepts Demonstrated in Codebase)

| Engineering Concept | Concrete Location in LHM |
| :--- | :--- |
| **Graceful HTTP Server Shutdown & Timeouts** | `cmd/server/main.go` (`ReadHeaderTimeout`, `signal.NotifyContext`, `srv.Shutdown`) |
| **Dependency Injection Without Mock Frameworks** | `internal/api/handler.go` (`Collector` struct + `NewMetricsHandler` / `NewPrometheusMetricsHandler`) |
| **Cross-OS Build Tags & Syscall Isolation** | `internal/metrics/disk.go`, `disk_unix.go`, `disk_other.go` (`//go:build unix` vs `!unix`) |
| **Linux `/proc` Streaming & Numeric Safety** | `internal/metrics/{proc,host,cpu,memory,network,diskstats}.go` (`bufio.Scanner`, `math.MaxUint64`) |
| **Subprocess Timeouts via `context`** | `internal/metrics/systemd.go` (`exec.CommandContext`) |
| **Resilient / Degraded-Mode Telemetry** | `internal/api/prometheus.go` (fatal core errors vs graceful optional metrics) |
| **Reverse Proxy, `systemd` & Alerting Pipeline** | `deploy/nginx.conf`, `deploy/monitoring/{docker-compose,prometheus,alerts,alertmanager}.yml` |
| **Idempotent IaC & Least-Privilege User** | `deploy/ansible/{group_vars/all,deploy-lhm,deploy-monitoring}.yml` |

---

## I. Next Development Steps (Optional Enhancements)

1. **Linux Host & CI Validation**: Push `dev` (and sync `main` cleanly if authorized), run GitHub Actions CI (`-race`, Docker build), and validate `promtool` / Alertmanager / Grafana 11-panel dashboard + Ansible `--check --diff` on the Linux host.
2. **Untracked Alertmanager Webhook Override**: Wire real notification delivery (Slack/Telegram/email) via an untracked local/vault file without committing secrets.
3. **Optional `/api/v1/metrics` JSON Parity & `govulncheck`**: Decide if `/api/v1/metrics` should expose network/disk I/O/systemd fields too, and optionally add `govulncheck` to CI.

---

## J. Important Warnings & Constraints

- **Never commit secrets**: Never commit `.env*`, Alertmanager webhook URLs/tokens, SMTP credentials, or SSH keys.
- **Port `80` vs `8080`**: Prometheus scrapes `host.docker.internal:80` (Nginx), NOT `8080` directly.
- **Git `main` History**: `main` was intentionally reset locally to `5fc2735` per user request; syncing `origin/main` requires explicit `git push --force-with-lease origin main` by the user.
- **No Unrequested Remote Actions**: Never push commits, run Ansible against live hosts, or alter host `systemd`/Nginx without explicit approval.
