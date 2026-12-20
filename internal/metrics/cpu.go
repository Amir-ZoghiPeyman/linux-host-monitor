package metrics

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type CPU struct {
	Load1  float64 `json:"load_1"`
	Load5  float64 `json:"load_5"`
	Load15 float64 `json:"load_15"`
	Cores  int     `json:"cores"`
}

func CollectCPU() (CPU, error) {
	loadData, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return CPU{}, fmt.Errorf("read /proc/loadavg: %w", err)
	}

	fields := strings.Fields(string(loadData))
	if len(fields) < 3 {
		return CPU{}, fmt.Errorf("unexpected /proc/loadavg format: %q", strings.TrimSpace(string(loadData)))
	}

	load1, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return CPU{}, fmt.Errorf("parse load_1: %w", err)
	}

	load5, err := strconv.ParseFloat(fields[1], 64)
	if err != nil {
		return CPU{}, fmt.Errorf("parse load_5: %w", err)
	}

	load15, err := strconv.ParseFloat(fields[2], 64)
	if err != nil {
		return CPU{}, fmt.Errorf("parse load_15: %w", err)
	}

	cores, err := countCPUCores()
	if err != nil {
		return CPU{}, err
	}

	return CPU{
		Load1:  load1,
		Load5:  load5,
		Load15: load15,
		Cores:  cores,
	}, nil
}

func countCPUCores() (int, error) {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return 0, fmt.Errorf("read /proc/cpuinfo: %w", err)
	}

	cores := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "processor") {
			cores++
		}
	}

	if cores == 0 {
		return 0, fmt.Errorf("no processor entries found in /proc/cpuinfo")
	}

	return cores, nil
}
