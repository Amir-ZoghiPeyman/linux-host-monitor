package metrics

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCollectDiskIO(t *testing.T) {
	tmpDir := t.TempDir()
	diskFile := filepath.Join(tmpDir, "diskstats")

	content := `   7       0 loop0 0 0 0 0 0 0 0 0 0 0 0
 259       0 nvme0n1 100 0 800 50 200 0 1600 120 0 90 170
`
	if err := os.WriteFile(diskFile, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp diskstats: %v", err)
	}

	t.Setenv("LHM_PROC_DISKSTATS", diskFile)

	stats, err := CollectDiskIO()
	if err != nil {
		t.Fatalf("CollectDiskIO failed: %v", err)
	}
	if len(stats) != 1 {
		t.Fatalf("expected 1 device, got %d", len(stats))
	}
	if stats[0].Device != "nvme0n1" || stats[0].ReadBytes != 800*512 || stats[0].WriteBytes != 1600*512 {
		t.Fatalf("unexpected stats: %+v", stats[0])
	}
}
