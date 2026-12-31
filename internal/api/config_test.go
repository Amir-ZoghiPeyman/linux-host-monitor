package api

import (
	"slices"
	"testing"
)

func TestSystemdUnitsFromEnv(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want []string
	}{
		{
			name: "custom comma-separated list",
			env:  " sshd , docker , , linux-host-monitor ",
			want: []string{"sshd", "docker", "linux-host-monitor"},
		},
		{
			name: "empty falls back to defaults",
			env:  "",
			want: []string{"nginx", "linux-host-monitor"},
		},
		{
			name: "whitespace only falls back to defaults",
			env:  " , , ",
			want: []string{"nginx", "linux-host-monitor"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("LHM_SYSTEMD_UNITS", tc.env)
			got := systemdUnitsFromEnv()
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestProcRootFromEnv(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want string
	}{
		{name: "empty defaults to /proc", env: "", want: "/proc"},
		{name: "strips trailing slash", env: "/host/proc/", want: "/host/proc"},
		{name: "preserves root slash", env: "/", want: "/"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("LHM_PROC_ROOT", tc.env)
			if got := procRootFromEnv(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
