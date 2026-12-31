package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"

	"github.com/Amir-ZoghiPeyman/linux-host-monitor/internal/metrics"
)

func stubCollector() Collector {
	return Collector{
		Host: func() (metrics.Host, error) {
			return metrics.Host{Hostname: "test-host", UptimeSeconds: 123.45}, nil
		},
		CPU: func() (metrics.CPU, error) {
			return metrics.CPU{Load1: 0.5, Load5: 0.4, Load15: 0.3, Cores: 4}, nil
		},
		Memory: func() (metrics.Memory, error) {
			return metrics.Memory{TotalBytes: 8000, AvailableBytes: 5000, UsedBytes: 3000}, nil
		},
		Disk: func(mount string) (metrics.Disk, error) {
			return metrics.Disk{MountPath: mount, TotalBytes: 10000, AvailableBytes: 4000, UsedBytes: 6000}, nil
		},
		Systemd: func(units []string) []metrics.SystemdUnitStatus {
			out := make([]metrics.SystemdUnitStatus, 0, len(units))
			for _, u := range units {
				out = append(out, metrics.SystemdUnitStatus{Unit: u, Active: true, Value: 1})
			}
			return out
		},
		Network: func() ([]metrics.NetworkInterfaceStats, error) {
			return []metrics.NetworkInterfaceStats{
				{Device: "lo", ReceiveBytes: 100, TransmitBytes: 100},
				{Device: "eth0", ReceiveBytes: 5000, TransmitBytes: 9000, ReceiveDrops: 1, TransmitDrops: 2},
			}, nil
		},
		DiskIO: func() ([]metrics.DiskIOStats, error) {
			return []metrics.DiskIOStats{
				{Device: "nvme0n1", ReadBytes: 4096, WriteBytes: 8192, IOTimeMillis: 1500},
			}, nil
		},
	}
}

func TestHealthEndpoint(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		wantStatus int
	}{
		{name: "get returns ok", method: http.MethodGet, wantStatus: http.StatusOK},
		{name: "post rejected", method: http.MethodPost, wantStatus: http.StatusMethodNotAllowed},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/v1/health", nil)
			rec := httptest.NewRecorder()

			HealthHandler(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d", tc.wantStatus, rec.Code)
			}
			if tc.wantStatus == http.StatusOK {
				if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
					t.Fatalf("expected JSON content-type, got %q", ct)
				}
			}
		})
	}
}

func TestMetricsHandler(t *testing.T) {
	t.Run("returns valid JSON snapshot", func(t *testing.T) {
		handler := NewMetricsHandler(stubCollector())
		req := httptest.NewRequest(http.MethodGet, "/api/v1/metrics", nil)
		rec := httptest.NewRecorder()

		handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("expected JSON content-type, got %q", ct)
		}

		var resp MetricsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode JSON response: %v", err)
		}
		if resp.Host.Hostname != "test-host" || resp.CPU.Cores != 4 || resp.Memory.UsedBytes != 3000 || resp.Disk.MountPath != "/" {
			t.Fatalf("unexpected response payload: %+v", resp)
		}
	})

	t.Run("rejects non-GET method", func(t *testing.T) {
		handler := NewMetricsHandler(stubCollector())
		req := httptest.NewRequest(http.MethodPost, "/api/v1/metrics", nil)
		rec := httptest.NewRecorder()

		handler(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected status 405, got %d", rec.Code)
		}
	})

	t.Run("returns 500 when core collector fails", func(t *testing.T) {
		c := stubCollector()
		c.Memory = func() (metrics.Memory, error) {
			return metrics.Memory{}, errors.New("meminfo unavailable")
		}
		handler := NewMetricsHandler(c)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/metrics", nil)
		rec := httptest.NewRecorder()

		handler(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", rec.Code)
		}
	})
}

func TestPrometheusMetricsHandler(t *testing.T) {
	t.Run("emits core, systemd, network, and disk I/O metrics while skipping loopback", func(t *testing.T) {
		t.Setenv("LHM_SYSTEMD_UNITS", "nginx,linux-host-monitor")
		handler := NewPrometheusMetricsHandler(stubCollector())
		req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
		rec := httptest.NewRecorder()

		handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/plain") {
			t.Fatalf("expected text/plain content-type, got %q", ct)
		}

		body := rec.Body.String()
		for _, want := range []string{
			`host_uptime_seconds{hostname="test-host"} 123.45`,
			`host_cpu_cores 4`,
			`host_cpu_load_average{interval="5m"} 0.40`,
			`host_memory_bytes{type="available"} 5000`,
			`host_disk_bytes{mount="/",type="used"} 6000`,
			`host_systemd_unit_active{unit="nginx"} 1`,
			`host_net_receive_bytes_total{device="eth0"} 5000`,
			`host_net_transmit_drops_total{device="eth0"} 2`,
			`host_disk_read_bytes_total{device="nvme0n1"} 4096`,
			`host_disk_io_time_seconds_total{device="nvme0n1"} 1.500`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("expected %q in /metrics body:\n%s", want, body)
			}
		}

		if strings.Contains(body, `device="lo"`) {
			t.Errorf("expected loopback device 'lo' to be omitted from /metrics output")
		}
	})

	t.Run("degrades gracefully when optional network and disk IO collectors fail", func(t *testing.T) {
		c := stubCollector()
		c.Network = func() ([]metrics.NetworkInterfaceStats, error) {
			return nil, errors.New("proc net unreadable")
		}
		c.DiskIO = func() ([]metrics.DiskIOStats, error) {
			return nil, errors.New("proc diskstats unreadable")
		}
		handler := NewPrometheusMetricsHandler(c)
		req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
		rec := httptest.NewRecorder()

		handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200 on degraded optional collectors, got %d", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "host_uptime_seconds") {
			t.Error("expected core metrics to still be present")
		}
		if strings.Contains(body, "host_net_") || strings.Contains(body, "host_disk_read_bytes_total") {
			t.Error("expected failed optional collector sections to be omitted")
		}
	})

	t.Run("returns 500 when mandatory collector fails", func(t *testing.T) {
		c := stubCollector()
		c.Disk = func(string) (metrics.Disk, error) {
			return metrics.Disk{}, errors.New("statfs failed")
		}
		handler := NewPrometheusMetricsHandler(c)
		req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
		rec := httptest.NewRecorder()

		handler(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected status 500, got %d", rec.Code)
		}
	})
}

func TestLivePrometheusMetricsEndpointLinux(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("live /proc and Statfs('/') HTTP smoke test runs on Linux")
	}

	t.Setenv("LHM_PROC_ROOT", "")
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()

	PrometheusMetricsHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	for _, metric := range []string{
		"host_uptime_seconds",
		"host_cpu_cores",
		"host_cpu_load_average",
		"host_memory_bytes",
	} {
		if !strings.Contains(body, metric) {
			t.Errorf("expected metric %q in /metrics response", metric)
		}
	}
}
