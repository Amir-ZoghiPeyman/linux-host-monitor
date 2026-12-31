package metrics

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCollectHostWithProcRoot(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		writeFile  bool
		wantUptime float64
		wantErr    bool
	}{
		{
			name:       "valid uptime",
			content:    "12345.67 89012.34\n",
			writeFile:  true,
			wantUptime: 12345.67,
		},
		{
			name:      "empty uptime file",
			content:   "   \n",
			writeFile: true,
			wantErr:   true,
		},
		{
			name:      "missing uptime file",
			writeFile: false,
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			procRoot := t.TempDir()
			t.Setenv("LHM_PROC_ROOT", procRoot)

			if tc.writeFile {
				if err := os.WriteFile(filepath.Join(procRoot, "uptime"), []byte(tc.content), 0o600); err != nil {
					t.Fatalf("write uptime fixture: %v", err)
				}
			}

			got, err := CollectHost()
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("CollectHost failed: %v", err)
			}
			if got.Hostname == "" {
				t.Error("expected non-empty hostname")
			}
			if got.UptimeSeconds != tc.wantUptime {
				t.Errorf("uptime = %v, want %v", got.UptimeSeconds, tc.wantUptime)
			}
		})
	}
}

func TestCollectCPUWithProcRoot(t *testing.T) {
	tests := []struct {
		name      string
		loadavg   string
		cpuinfo   string
		wantCores int
		wantLoad5 float64
		wantErr   bool
	}{
		{
			name:      "valid two cores",
			loadavg:   "0.52 0.44 0.31 1/120 4567\n",
			cpuinfo:   "processor\t: 0\nmodel name\t: Test\n\nprocessor\t: 1\nmodel name\t: Test\n",
			wantCores: 2,
			wantLoad5: 0.44,
		},
		{
			name:    "invalid loadavg fields",
			loadavg: "0.52 0.44\n",
			cpuinfo: "processor\t: 0\n",
			wantErr: true,
		},
		{
			name:    "no processor entries",
			loadavg: "0.52 0.44 0.31\n",
			cpuinfo: "vendor_id\t: GenuineIntel\n",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			procRoot := t.TempDir()
			t.Setenv("LHM_PROC_ROOT", procRoot)

			if err := os.WriteFile(filepath.Join(procRoot, "loadavg"), []byte(tc.loadavg), 0o600); err != nil {
				t.Fatalf("write loadavg fixture: %v", err)
			}
			if err := os.WriteFile(filepath.Join(procRoot, "cpuinfo"), []byte(tc.cpuinfo), 0o600); err != nil {
				t.Fatalf("write cpuinfo fixture: %v", err)
			}

			got, err := CollectCPU()
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("CollectCPU failed: %v", err)
			}
			if got.Cores != tc.wantCores {
				t.Errorf("cores = %d, want %d", got.Cores, tc.wantCores)
			}
			if got.Load5 != tc.wantLoad5 {
				t.Errorf("load5 = %v, want %v", got.Load5, tc.wantLoad5)
			}
		})
	}
}

func TestCollectMemoryWithProcRoot(t *testing.T) {
	tests := []struct {
		name    string
		meminfo string
		want    Memory
		wantErr bool
	}{
		{
			name: "valid meminfo",
			meminfo: `MemTotal:        8000000 kB
MemFree:         1000000 kB
MemAvailable:    5000000 kB
`,
			want: Memory{
				TotalBytes:     8000000 * 1024,
				AvailableBytes: 5000000 * 1024,
				UsedBytes:      3000000 * 1024,
			},
		},
		{
			name: "available exceeds total clamps used",
			meminfo: `MemTotal:        100 kB
MemAvailable:    200 kB
`,
			want: Memory{
				TotalBytes:     100 * 1024,
				AvailableBytes: 200 * 1024,
				UsedBytes:      0,
			},
		},
		{
			name:    "missing memtotal",
			meminfo: "MemAvailable: 5000 kB\n",
			wantErr: true,
		},
		{
			name:    "overflow uint64 bytes",
			meminfo: "MemTotal: 18446744073709551615 kB\nMemAvailable: 100 kB\n",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			procRoot := t.TempDir()
			t.Setenv("LHM_PROC_ROOT", procRoot)

			if err := os.WriteFile(filepath.Join(procRoot, "meminfo"), []byte(tc.meminfo), 0o600); err != nil {
				t.Fatalf("write meminfo fixture: %v", err)
			}

			got, err := CollectMemory()
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("CollectMemory failed: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestCollectDiskLogic(t *testing.T) {
	tests := []struct {
		name      string
		mountPath string
		statFn    func(string) (uint64, uint64, error)
		want      Disk
		wantErr   bool
	}{
		{
			name:      "empty mount defaults to root",
			mountPath: "",
			statFn: func(p string) (uint64, uint64, error) {
				if p != "/" {
					return 0, 0, errors.New("unexpected mount")
				}
				return 1000, 400, nil
			},
			want: Disk{
				MountPath:      "/",
				TotalBytes:     1000,
				AvailableBytes: 400,
				UsedBytes:      600,
			},
		},
		{
			name:      "available exceeding total clamps used to zero",
			mountPath: "/var",
			statFn: func(string) (uint64, uint64, error) {
				return 500, 800, nil
			},
			want: Disk{
				MountPath:      "/var",
				TotalBytes:     500,
				AvailableBytes: 800,
				UsedBytes:      0,
			},
		},
		{
			name:      "stat error propagates",
			mountPath: "/",
			statFn: func(string) (uint64, uint64, error) {
				return 0, 0, errors.New("boom")
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := collectDisk(tc.mountPath, tc.statFn)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("collectDisk failed: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestLiveLinuxHostCollectors(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("live /proc and Statfs('/') smoke test runs on Linux")
	}

	t.Setenv("LHM_PROC_ROOT", "")

	h, err := CollectHost()
	if err != nil {
		t.Fatalf("CollectHost returned error: %v", err)
	}
	if h.Hostname == "" || h.UptimeSeconds < 0 {
		t.Errorf("unexpected host stats: %+v", h)
	}

	c, err := CollectCPU()
	if err != nil {
		t.Fatalf("CollectCPU returned error: %v", err)
	}
	if c.Cores != runtime.NumCPU() {
		t.Errorf("expected %d cores, got %d", runtime.NumCPU(), c.Cores)
	}

	m, err := CollectMemory()
	if err != nil {
		t.Fatalf("CollectMemory returned error: %v", err)
	}
	if m.TotalBytes == 0 || m.AvailableBytes > m.TotalBytes {
		t.Errorf("unexpected memory stats: %+v", m)
	}

	d, err := CollectDisk("/")
	if err != nil {
		t.Fatalf("CollectDisk returned error: %v", err)
	}
	if d.TotalBytes == 0 || d.AvailableBytes > d.TotalBytes {
		t.Errorf("unexpected disk stats: %+v", d)
	}
}
