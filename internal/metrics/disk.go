package metrics

import (
	"fmt"
	"syscall"
)

type Disk struct {
	MountPath      string `json:"mount_path"`
	TotalBytes     uint64 `json:"total_bytes"`
	AvailableBytes uint64 `json:"available_bytes"`
	UsedBytes      uint64 `json:"used_bytes"`
}

func CollectDisk(mountPath string) (Disk, error) {
	if mountPath == "" {
		mountPath = "/"
	}

	var stat syscall.Statfs_t
	if err := syscall.Statfs(mountPath, &stat); err != nil {
		return Disk{}, fmt.Errorf("statfs %s: %w", mountPath, err)
	}

	blockSize := uint64(stat.Bsize)
	totalBytes := stat.Blocks * blockSize
	availableBytes := stat.Bavail * blockSize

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
