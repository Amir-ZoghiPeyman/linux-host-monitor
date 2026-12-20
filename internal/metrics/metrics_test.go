package metrics

import (
	"runtime"
	"testing"
)

func TestCollectHost(t *testing.T) {
	h, err := CollectHost()
	if err != nil {
		t.Fatalf("CollectHost returned error: %v", err)
	}
	if h.Hostname == "" {
		t.Error("expected non-empty hostname")
	}
	if h.UptimeSeconds < 0 {
		t.Errorf("expected non-negative uptime, got %v", h.UptimeSeconds)
	}
}

func TestCollectCPU(t *testing.T) {
	c, err := CollectCPU()
	if err != nil {
		t.Fatalf("CollectCPU returned error: %v", err)
	}
	if c.Cores != runtime.NumCPU() {
		t.Errorf("expected %d cores, got %d", runtime.NumCPU(), c.Cores)
	}
	if c.Load1 < 0 || c.Load5 < 0 || c.Load15 < 0 {
		t.Errorf("unexpected negative load averages: %+v", c)
	}
}

func TestCollectMemory(t *testing.T) {
	m, err := CollectMemory()
	if err != nil {
		t.Fatalf("CollectMemory returned error: %v", err)
	}
	if m.TotalBytes == 0 {
		t.Error("expected TotalBytes > 0")
	}
	if m.AvailableBytes > m.TotalBytes {
		t.Errorf("AvailableBytes (%d) exceeds TotalBytes (%d)", m.AvailableBytes, m.TotalBytes)
	}
}

func TestCollectDisk(t *testing.T) {
	d, err := CollectDisk("/")
	if err != nil {
		t.Fatalf("CollectDisk returned error: %v", err)
	}
	if d.TotalBytes == 0 {
		t.Error("expected TotalBytes > 0")
	}
	if d.AvailableBytes > d.TotalBytes {
		t.Errorf("AvailableBytes (%d) exceeds TotalBytes (%d)", d.AvailableBytes, d.TotalBytes)
	}
}
