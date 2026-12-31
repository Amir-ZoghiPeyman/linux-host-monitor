# LHM (Linux Host Monitor) — Incidents & Troubleshooting Playbooks

Evidence-based troubleshooting notes and historical operational incidents for **LHM (`linux-host-monitor`)**.

## Playbook Template

1. **Symptom**: Observable failure, HTTP status, or log output.
2. **Root Cause**: Verified underlying issue in code, config, or host environment.
3. **Diagnostic Check**: Read-only commands to isolate the cause.
4. **Resolution**: Minimal safe fix.
5. **Prevention / Follow-up**: Test, lint, or config safeguard.

---

## Incident 01 — Prometheus Crash Loop & Label Regression in `alerts.yml` (Resolved)

- **Symptom**: `lhm-prometheus` container entered a restart loop on startup after adding alerting rules (`d5f5ad7`), and after deduplication the `HighCpuLoadAverage5m` rule queried `{period="5m"}` instead of `{interval="5m"}`.
- **Root Cause**: Duplicate `rules:` keys inside `deploy/monitoring/alerts.yml` broke YAML structure; deduplication inadvertently kept the stale `period="5m"` selector instead of `interval="5m"` emitted by `internal/api/prometheus.go`.
- **Resolution**:
  - Deduplicated `rules:` in commit `d5f5ad7`.
  - Fixed `HighCpuLoadAverage5m` in `deploy/monitoring/alerts.yml` to use `host_cpu_load_average{interval="5m"} > 4` and added `HostNetTransmitDropsSpike`.
- **Diagnostic Check**: `curl -s http://127.0.0.1:8080/metrics | grep host_cpu_load_average`

---

## Incident 02 — Port `8000` `502 Bad Gateway` Isolation (Historical Host Triage)

- **Symptom**: Requests to port `8000` on the Linux host returned HTTP `502`.
- **Root Cause**: Port `8000` belonged to a separate service/proxy on the host, unrelated to LHM. LHM binds to `127.0.0.1:8080` behind Nginx on `:80`.
- **Diagnostic Check**:
  ```bash
  systemctl status linux-host-monitor.service --no-pager -l
  curl -i http://127.0.0.1:8080/api/v1/health
  curl -i http://127.0.0.1/api/v1/health
  journalctl -u linux-host-monitor.service -n 30 --no-pager
  ```
- **Takeaway**: Always isolate the direct backend loopback endpoint (`127.0.0.1:8080`) before blaming the reverse proxy or backend process.

---

## Incident 03 — Docker Swarm GHCR `denied` Rollback (Historical Decision)

- **Symptom**: Docker Swarm deployment attempts failed with GHCR registry `denied` errors.
- **Root Cause**: Registry authentication/pull friction in Swarm mode.
- **Resolution**: Reverted cluster/Swarm setup cleanly back to single-host `systemd` + Nginx + Docker Compose (`deploy/monitoring/docker-compose.yml`).

---

## Incident 04 — `syscall.Statfs` Build Failure on Windows Workstations (Resolved)

- **Symptom**: Running `go vet ./...` or `go test ./...` natively on `windows/amd64` previously failed in `internal/metrics/disk.go` with `undefined: syscall.Statfs_t` and `undefined: syscall.Statfs`.
- **Root Cause**: `syscall.Statfs` was compiled unconditionally without OS build tags.
- **Resolution**: Split OS-specific `statFS` into `internal/metrics/disk_unix.go` (`//go:build unix`) and `internal/metrics/disk_other.go` (`//go:build !unix`, returning `errors.ErrUnsupported`), while keeping `collectDisk` logic testable everywhere and guarding live Linux smoke tests with `runtime.GOOS != "linux"`.
