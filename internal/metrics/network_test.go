package metrics

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCollectNetwork(t *testing.T) {
	content := `Inter-|   Receive                                                |  Transmit
 face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed
    lo: 1000 10 0 0 0 0 0 0 2000 20 0 0 0 0 0 0
  eth0: 5000 50 1 2 0 0 0 0 9000 90 3 4 0 0 0 0
`

	t.Run("via LHM_PROC_NET_DEV override", func(t *testing.T) {
		tmpDir := t.TempDir()
		procFile := filepath.Join(tmpDir, "dev")
		if err := os.WriteFile(procFile, []byte(content), 0o600); err != nil {
			t.Fatalf("write temp proc file: %v", err)
		}

		t.Setenv("LHM_PROC_NET_DEV", procFile)

		stats, err := CollectNetwork()
		if err != nil {
			t.Fatalf("CollectNetwork failed: %v", err)
		}
		if len(stats) != 2 {
			t.Fatalf("expected 2 interfaces, got %d", len(stats))
		}
		if stats[1].Device != "eth0" || stats[1].ReceiveBytes != 5000 || stats[1].TransmitDrops != 4 {
			t.Fatalf("unexpected eth0 stats: %+v", stats[1])
		}
	})

	t.Run("via LHM_PROC_ROOT fallback", func(t *testing.T) {
		procRoot := t.TempDir()
		netDir := filepath.Join(procRoot, "net")
		if err := os.MkdirAll(netDir, 0o755); err != nil {
			t.Fatalf("mkdir net dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(netDir, "dev"), []byte(content), 0o600); err != nil {
			t.Fatalf("write net/dev fixture: %v", err)
		}

		t.Setenv("LHM_PROC_NET_DEV", "")
		t.Setenv("LHM_PROC_ROOT", procRoot)

		stats, err := CollectNetwork()
		if err != nil {
			t.Fatalf("CollectNetwork via LHM_PROC_ROOT failed: %v", err)
		}
		if len(stats) != 2 || stats[1].Device != "eth0" {
			t.Fatalf("unexpected stats: %+v", stats)
		}
	})
}
