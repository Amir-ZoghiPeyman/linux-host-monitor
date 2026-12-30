package metrics

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const sectorSizeBytes uint64 = 512

type DiskIOStats struct {
	Device         string
	ReadsCompleted uint64
	ReadBytes      uint64
	WritesCompleted uint64
	WriteBytes     uint64
	IOTimeMillis   uint64
}

// CollectDiskIO reads block device I/O counters from /proc/diskstats (or LHM_PROC_DISKSTATS).
func CollectDiskIO() ([]DiskIOStats, error) {
	path := os.Getenv("LHM_PROC_DISKSTATS")
	if path == "" {
		path = "/proc/diskstats"
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var stats []DiskIOStats
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 13 {
			continue
		}

		device := fields[2]
		if strings.HasPrefix(device, "loop") || strings.HasPrefix(device, "ram") {
			continue
		}

		readsCompleted, err := strconv.ParseUint(fields[3], 10, 64)
		if err != nil {
			continue
		}
		readSectors, _ := strconv.ParseUint(fields[5], 10, 64)
		writesCompleted, _ := strconv.ParseUint(fields[7], 10, 64)
		writeSectors, _ := strconv.ParseUint(fields[9], 10, 64)
		ioTimeMs, _ := strconv.ParseUint(fields[12], 10, 64)

		stats = append(stats, DiskIOStats{
			Device:          device,
			ReadsCompleted:  readsCompleted,
			ReadBytes:       readSectors * sectorSizeBytes,
			WritesCompleted: writesCompleted,
			WriteBytes:      writeSectors * sectorSizeBytes,
			IOTimeMillis:    ioTimeMs,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan %s: %w", path, err)
	}

	return stats, nil
}
