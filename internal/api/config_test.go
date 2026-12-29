package api

import "testing"

func TestSystemdUnitsFromEnv(t *testing.T) {
	t.Setenv("LHM_SYSTEMD_UNITS", " sshd , docker , , linux-host-monitor ")
	got := systemdUnitsFromEnv()
	want := []string{"sshd", "docker", "linux-host-monitor"}

	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d]=%q, want %q", i, got[i], want[i])
		}
	}
}

func TestProcRootFromEnvDefault(t *testing.T) {
	t.Setenv("LHM_PROC_ROOT", "")
	if got := procRootFromEnv(); got != "/proc" {
		t.Fatalf("got %q, want /proc", got)
	}
}
