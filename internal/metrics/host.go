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

	uptimePath := procFilePath("", "uptime")
	data, err := os.ReadFile(uptimePath)
	if err != nil {
		return Host{}, fmt.Errorf("read %s: %w", uptimePath, err)
	}

	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return Host{}, fmt.Errorf("unexpected %s format: %q", uptimePath, strings.TrimSpace(string(data)))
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
