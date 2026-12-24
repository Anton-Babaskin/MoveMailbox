//go:build !windows

package migrator

// The engine for these systems accepts any path; see engine_path_windows.go.
func startableEngine(binary string) (string, []string, error) { return binary, nil, nil }
