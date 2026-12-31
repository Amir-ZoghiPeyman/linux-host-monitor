package metrics

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const bytesPerKiB uint64 = 1024

type Memory struct {
	TotalBytes     uint64 `json:"total_bytes"`
	AvailableBytes uint64 `json:"available_bytes"`
	UsedBytes      uint64 `json:"used_bytes"`
}

func CollectMemory() (Memory, error) {
	meminfoPath := procFilePath("", "meminfo")
	data, err := os.ReadFile(meminfoPath)
	if err != nil {
		return Memory{}, fmt.Errorf("read %s: %w", meminfoPath, err)
	}

	var totalKB uint64
	var availableKB uint64
	var hasTotal bool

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
			hasTotal = true
		case "MemAvailable:":
			val, err := strconv.ParseUint(fields[1], 10, 64)
			if err != nil {
				return Memory{}, fmt.Errorf("parse MemAvailable: %w", err)
			}
			availableKB = val
		}
	}

	if !hasTotal {
		return Memory{}, fmt.Errorf("MemTotal not found in %s", meminfoPath)
	}
	if totalKB > math.MaxUint64/bytesPerKiB || availableKB > math.MaxUint64/bytesPerKiB {
		return Memory{}, fmt.Errorf("memory value overflows uint64 bytes")
	}

	totalBytes := totalKB * bytesPerKiB
	availableBytes := availableKB * bytesPerKiB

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
