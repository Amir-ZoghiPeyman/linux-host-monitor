package metrics

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Memory struct {
	TotalBytes     uint64 `json:"total_bytes"`
	AvailableBytes uint64 `json:"available_bytes"`
	UsedBytes      uint64 `json:"used_bytes"`
}

func CollectMemory() (Memory, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return Memory{}, fmt.Errorf("read /proc/meminfo: %w", err)
	}

	var totalKB uint64
	var availableKB uint64

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		switch fields[0] {
		case "MemTotal:":
			val, err := strconv.ParseUint(fields[1], 10, 64)
			if err != nil {
				return Memory{}, fmt.Errorf("parse MemTotal: %w", err)
			}
			totalKB = val
		case "MemAvailable:":
			val, err := strconv.ParseUint(fields[1], 10, 64)
			if err != nil {
				return Memory{}, fmt.Errorf("parse MemAvailable: %w", err)
			}
			availableKB = val
		}
	}

	totalBytes := totalKB * 1024
	availableBytes := availableKB * 1024

	var usedBytes uint64
	if totalBytes >= availableBytes {
		usedBytes = totalBytes - availableBytes
	}

	return Memory{
		TotalBytes:     totalBytes,
		AvailableBytes: availableBytes,
		UsedBytes:      usedBytes,
	}, nil
}
