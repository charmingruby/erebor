package postgrex //nolint:testpackage // Exercise module discovery without a PostgreSQL server.

import (
	"os"
	"path/filepath"
	"testing"
)

func TestModuleRootUsesNearestGoMod(t *testing.T) {
	workspace := t.TempDir()
	module := filepath.Join(workspace, "consumer")
	callerDir := filepath.Join(module, "internal", "ticket")
	if err := os.MkdirAll(callerDir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{workspace, module} {
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	got := moduleRoot(t, filepath.Join(callerDir, "setup_test.go"))
	if got != module {
		t.Fatalf("moduleRoot = %q, want %q", got, module)
	}
}
