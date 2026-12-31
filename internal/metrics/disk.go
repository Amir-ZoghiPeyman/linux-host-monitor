package metrics

import "fmt"

type Disk struct {
	MountPath      string `json:"mount_path"`
	TotalBytes     uint64 `json:"total_bytes"`
	AvailableBytes uint64 `json:"available_bytes"`
	UsedBytes      uint64 `json:"used_bytes"`
}

func CollectDisk(mountPath string) (Disk, error) {
	return collectDisk(mountPath, statFS)
}

func collectDisk(mountPath string, statFn func(string) (uint64, uint64, error)) (Disk, error) {
	if mountPath == "" {
		mountPath = "/"
	}

	totalBytes, availableBytes, err := statFn(mountPath)
	if err != nil {
		return Disk{}, fmt.Errorf("statfs %s: %w", mountPath, err)
	}

	var usedBytes uint64
	if totalBytes >= availableBytes {
		usedBytes = totalBytes - availableBytes
	}

	return Disk{
		MountPath:      mountPath,
		TotalBytes:     totalBytes,
		AvailableBytes: availableBytes,
		UsedBytes:      usedBytes,
	}, nil
}
