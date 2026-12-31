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
	loadavgPath := procFilePath("", "loadavg")
	loadData, err := os.ReadFile(loadavgPath)
	if err != nil {
		return CPU{}, fmt.Errorf("read %s: %w", loadavgPath, err)
	}

	fields := strings.Fields(string(loadData))
	if len(fields) < 3 {
		return CPU{}, fmt.Errorf("unexpected %s format: %q", loadavgPath, strings.TrimSpace(string(loadData)))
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

	cores, err := countCPUCores(procFilePath("", "cpuinfo"))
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

func countCPUCores(cpuinfoPath string) (int, error) {
	data, err := os.ReadFile(cpuinfoPath)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", cpuinfoPath, err)
	}

	cores := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "processor") {
			cores++
		}
	}

	if cores == 0 {
		return 0, fmt.Errorf("no processor entries found in %s", cpuinfoPath)
	}

	return cores, nil
}
