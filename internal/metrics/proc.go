package metrics

import (
	"os"
	"path/filepath"
	"strings"
)

// ProcRoot returns the configured procfs root directory from LHM_PROC_ROOT,
// defaulting to "/proc".
func ProcRoot() string {
	raw := strings.TrimSpace(os.Getenv("LHM_PROC_ROOT"))
	if raw == "" {
		return "/proc"
	}

	cleaned := strings.TrimRight(raw, "/\\")
	if cleaned == "" {
		return "/"
	}
	return cleaned
}

func procFilePath(overrideEnv string, parts ...string) string {
	if overrideEnv != "" {
		if override := strings.TrimSpace(os.Getenv(overrideEnv)); override != "" {
			return override
		}
	}
	elems := make([]string, 0, 1+len(parts))
	elems = append(elems, ProcRoot())
	elems = append(elems, parts...)
	return filepath.Join(elems...)
}
