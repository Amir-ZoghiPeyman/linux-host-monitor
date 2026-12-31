package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Amir-ZoghiPeyman/linux-host-monitor/internal/metrics"
)

// Collector groups telemetry collection functions for handler injection and testing.
type Collector struct {
	Host    func() (metrics.Host, error)
	CPU     func() (metrics.CPU, error)
	Memory  func() (metrics.Memory, error)
	Disk    func(string) (metrics.Disk, error)
	Systemd func([]string) []metrics.SystemdUnitStatus
	Network func() ([]metrics.NetworkInterfaceStats, error)
	DiskIO  func() ([]metrics.DiskIOStats, error)
}

var defaultCollector = Collector{
	Host:    metrics.CollectHost,
	CPU:     metrics.CollectCPU,
	Memory:  metrics.CollectMemory,
	Disk:    metrics.CollectDisk,
	Systemd: metrics.CollectSystemdUnits,
	Network: metrics.CollectNetwork,
	DiskIO:  metrics.CollectDiskIO,
}

func (c Collector) withDefaults() Collector {
	if c.Host == nil {
		c.Host = defaultCollector.Host
	}
	if c.CPU == nil {
		c.CPU = defaultCollector.CPU
	}
	if c.Memory == nil {
		c.Memory = defaultCollector.Memory
	}
	if c.Disk == nil {
		c.Disk = defaultCollector.Disk
	}
	if c.Systemd == nil {
		c.Systemd = defaultCollector.Systemd
	}
	if c.Network == nil {
		c.Network = defaultCollector.Network
	}
	if c.DiskIO == nil {
		c.DiskIO = defaultCollector.DiskIO
	}
	return c
}

type MetricsResponse struct {
	Host   metrics.Host   `json:"host"`
	CPU    metrics.CPU    `json:"cpu"`
	Memory metrics.Memory `json:"memory"`
	Disk   metrics.Disk   `json:"disk"`
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func MetricsHandler(w http.ResponseWriter, r *http.Request) {
	NewMetricsHandler(defaultCollector)(w, r)
}

// NewMetricsHandler returns an HTTP handler serving JSON host metrics using c.
func NewMetricsHandler(c Collector) http.HandlerFunc {
	collector := c.withDefaults()
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		host, err := collector.Host()
		if err != nil {
			http.Error(w, "failed to collect host metrics", http.StatusInternalServerError)
			return
		}

		cpu, err := collector.CPU()
		if err != nil {
			http.Error(w, "failed to collect cpu metrics", http.StatusInternalServerError)
			return
		}

		mem, err := collector.Memory()
		if err != nil {
			http.Error(w, "failed to collect memory metrics", http.StatusInternalServerError)
			return
		}

		disk, err := collector.Disk("/")
		if err != nil {
			http.Error(w, "failed to collect disk metrics", http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, MetricsResponse{
			Host:   host,
			CPU:    cpu,
			Memory: mem,
			Disk:   disk,
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "failed to encode json response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(append(data, '\n')); err != nil {
		log.Printf("write json response: %v", err)
	}
}
