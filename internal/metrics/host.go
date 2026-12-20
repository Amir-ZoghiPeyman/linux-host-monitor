package metrics

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Host struct {
	Hostname      string  `json:"hostname"`
	UptimeSeconds float64 `json:"uptime_seconds"`
}

func CollectHost() (Host, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return Host{}, fmt.Errorf("get hostname: %w", err)
	}

	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return Host{}, fmt.Errorf("read /proc/uptime: %w", err)
	}

	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return Host{}, fmt.Errorf("unexpected /proc/uptime format: %q", strings.TrimSpace(string(data)))
	}

	uptime, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return Host{}, fmt.Errorf("parse uptime: %w", err)
	}

	return Host{
		Hostname:      hostname,
		UptimeSeconds: uptime,
	}, nil
}
