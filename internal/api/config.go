package api

import (
	"os"
	"strings"
)

func systemdUnitsFromEnv() []string {
	raw := strings.TrimSpace(os.Getenv("LHM_SYSTEMD_UNITS"))
	if raw == "" {
		return []string{"nginx", "linux-host-monitor"}
	}

	parts := strings.Split(raw, ",")
	units := make([]string, 0, len(parts))
	for _, p := range parts {
		if u := strings.TrimSpace(p); u != "" {
			units = append(units, u)
		}
	}
	if len(units) == 0 {
		return []string{"nginx", "linux-host-monitor"}
	}
	return units
}

func procRootFromEnv() string {
	raw := strings.TrimSpace(os.Getenv("LHM_PROC_ROOT"))
	if raw == "" {
		return "/proc"
	}
	return strings.TrimRight(raw, "/")
}
