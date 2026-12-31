package metrics

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type NetworkInterfaceStats struct {
	Device          string
	ReceiveBytes    uint64
	ReceivePackets  uint64
	ReceiveErrors   uint64
	ReceiveDrops    uint64
	TransmitBytes   uint64
	TransmitPackets uint64
	TransmitErrors  uint64
	TransmitDrops   uint64
}

func CollectNetwork() ([]NetworkInterfaceStats, error) {
	path := procFilePath("LHM_PROC_NET_DEV", "net", "dev")

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var result []NetworkInterfaceStats
	scanner := bufio.NewScanner(f)
	lineNo := 0

	for scanner.Scan() {
		lineNo++
		if lineNo <= 2 {
			continue
		}

		line := strings.TrimSpace(scanner.Text())
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		device := strings.TrimSpace(parts[0])
		fields := strings.Fields(parts[1])
		if len(fields) < 16 {
			continue
		}

		stat, ok := parseNetworkFields(device, fields)
		if !ok {
			continue
		}
		result = append(result, stat)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan %s: %w", path, err)
	}

	return result, nil
}

func parseNetworkFields(device string, fields []string) (NetworkInterfaceStats, bool) {
	indices := []int{0, 1, 2, 3, 8, 9, 10, 11}
	vals := make([]uint64, len(indices))
	for i, idx := range indices {
		v, err := strconv.ParseUint(fields[idx], 10, 64)
		if err != nil {
			return NetworkInterfaceStats{}, false
		}
		vals[i] = v
	}

	return NetworkInterfaceStats{
		Device:          device,
		ReceiveBytes:    vals[0],
		ReceivePackets:  vals[1],
		ReceiveErrors:   vals[2],
		ReceiveDrops:    vals[3],
		TransmitBytes:   vals[4],
		TransmitPackets: vals[5],
		TransmitErrors:  vals[6],
		TransmitDrops:   vals[7],
	}, true
}
