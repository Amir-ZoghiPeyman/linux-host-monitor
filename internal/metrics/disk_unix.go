//go:build unix

package metrics

import (
	"fmt"
	"math"
	"syscall"
)

func statFS(mountPath string) (uint64, uint64, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(mountPath, &stat); err != nil {
		return 0, 0, err
	}
	if stat.Bsize <= 0 {
		return 0, 0, fmt.Errorf("invalid filesystem block size: %d", stat.Bsize)
	}

	blockSize := uint64(stat.Bsize)
	blocks := uint64(stat.Blocks)
	bavail := uint64(stat.Bavail)
	if blocks > math.MaxUint64/blockSize || bavail > math.MaxUint64/blockSize {
		return 0, 0, fmt.Errorf("filesystem byte count overflows uint64")
	}

	return blocks * blockSize, bavail * blockSize, nil
}
