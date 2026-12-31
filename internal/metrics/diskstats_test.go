package metrics

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCollectDiskIO(t *testing.T) {
	content := `   7       0 loop0 0 0 0 0 0 0 0 0 0 0 0
   1       0 ram0 0 0 0 0 0 0 0 0 0 0 0
 259       0 nvme0n1 100 0 800 50 200 0 1600 120 0 90 170
`

	t.Run("via LHM_PROC_DISKSTATS override", func(t *testing.T) {
		tmpDir := t.TempDir()
		diskFile := filepath.Join(tmpDir, "diskstats")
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
	})

	t.Run("via LHM_PROC_ROOT fallback", func(t *testing.T) {
		procRoot := t.TempDir()
		if err := os.WriteFile(filepath.Join(procRoot, "diskstats"), []byte(content), 0o600); err != nil {
			t.Fatalf("write diskstats fixture: %v", err)
		}

		t.Setenv("LHM_PROC_DISKSTATS", "")
		t.Setenv("LHM_PROC_ROOT", procRoot)

		stats, err := CollectDiskIO()
		if err != nil {
			t.Fatalf("CollectDiskIO via LHM_PROC_ROOT failed: %v", err)
		}
		if len(stats) != 1 || stats[0].Device != "nvme0n1" {
			t.Fatalf("unexpected stats: %+v", stats)
		}
	})
}
