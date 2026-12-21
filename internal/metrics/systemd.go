package metrics

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

type SystemdUnitStatus struct {
	Unit   string `json:"unit"`
	Active bool   `json:"active"`
	Value  int    `json:"value"`
}

func CollectSystemdUnits(units []string) []SystemdUnitStatus {
	results := make([]SystemdUnitStatus, 0, len(units))
	for _, u := range units {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		cmd := exec.CommandContext(ctx, "systemctl", "is-active", u)
		out, err := cmd.Output()
		cancel()

		state := strings.TrimSpace(string(out))
		active := err == nil && state == "active"
		val := 0
		if active {
			val = 1
		}
		results = append(results, SystemdUnitStatus{
			Unit:   u,
			Active: active,
			Value:  val,
		})
	}
	return results
}
