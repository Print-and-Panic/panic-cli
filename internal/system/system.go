package system

import "github.com/Print-and-Panic/panic-cli/internal/platform"

// CurrentSystem is the global entry point for system side-effects.
// It is initialized in cmd/root.go based on flags (e.g. --dry-run).
var CurrentSystem platform.System
