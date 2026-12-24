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
	path := os.Getenv("LHM_PROC_NET_DEV")
	if path == "" {
		path = "/proc/net/dev"
	}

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

		rxBytes, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			continue
		}
		rxPackets, _ := strconv.ParseUint(fields[1], 10, 64)
		rxErrors, _ := strconv.ParseUint(fields[2], 10, 64)
		rxDrops, _ := strconv.ParseUint(fields[3], 10, 64)

		txBytes, err := strconv.ParseUint(fields[8], 10, 64)
		if err != nil {
			continue
		}
		txPackets, _ := strconv.ParseUint(fields[9], 10, 64)
		txErrors, _ := strconv.ParseUint(fields[10], 10, 64)
		txDrops, _ := strconv.ParseUint(fields[11], 10, 64)

		result = append(result, NetworkInterfaceStats{
			Device:          device,
			ReceiveBytes:    rxBytes,
			ReceivePackets:  rxPackets,
			ReceiveErrors:   rxErrors,
			ReceiveDrops:    rxDrops,
			TransmitBytes:   txBytes,
			TransmitPackets: txPackets,
			TransmitErrors:  txErrors,
			TransmitDrops:   txDrops,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan %s: %w", path, err)
	}

	return result, nil
}
