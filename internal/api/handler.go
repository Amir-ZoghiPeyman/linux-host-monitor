package api

import (
	"encoding/json"
	"net/http"

	"github.com/Amir-ZoghiPeyman/linux-host-monitor/internal/metrics"
)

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
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	host, err := metrics.CollectHost()
	if err != nil {
		http.Error(w, "failed to collect host metrics", http.StatusInternalServerError)
		return
	}

	cpu, err := metrics.CollectCPU()
	if err != nil {
		http.Error(w, "failed to collect cpu metrics", http.StatusInternalServerError)
		return
	}

	mem, err := metrics.CollectMemory()
	if err != nil {
		http.Error(w, "failed to collect memory metrics", http.StatusInternalServerError)
		return
	}

	disk, err := metrics.CollectDisk("/")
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

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
