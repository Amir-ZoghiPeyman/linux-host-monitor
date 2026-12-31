package metrics

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const sectorSizeBytes uint64 = 512

type DiskIOStats struct {
	Device          string
	ReadsCompleted  uint64
	ReadBytes       uint64
	WritesCompleted uint64
	WriteBytes      uint64
	IOTimeMillis    uint64
}

// CollectDiskIO reads block device I/O counters from /proc/diskstats (or LHM_PROC_DISKSTATS / LHM_PROC_ROOT).
func CollectDiskIO() ([]DiskIOStats, error) {
	path := procFilePath("LHM_PROC_DISKSTATS", "diskstats")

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

		stat, ok := parseDiskIOFields(device, fields)
		if !ok {
			continue
		}
		stats = append(stats, stat)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan %s: %w", path, err)
	}

	return stats, nil
}

func parseDiskIOFields(device string, fields []string) (DiskIOStats, bool) {
	indices := []int{3, 5, 7, 9, 12}
	vals := make([]uint64, len(indices))
	for i, idx := range indices {
		v, err := strconv.ParseUint(fields[idx], 10, 64)
		if err != nil {
			return DiskIOStats{}, false
		}
		vals[i] = v
	}

	readSectors := vals[1]
	writeSectors := vals[3]
	if readSectors > math.MaxUint64/sectorSizeBytes || writeSectors > math.MaxUint64/sectorSizeBytes {
		return DiskIOStats{}, false
	}

	return DiskIOStats{
		Device:          device,
		ReadsCompleted:  vals[0],
		ReadBytes:       readSectors * sectorSizeBytes,
		WritesCompleted: vals[2],
		WriteBytes:      writeSectors * sectorSizeBytes,
		IOTimeMillis:    vals[4],
	}, true
}
