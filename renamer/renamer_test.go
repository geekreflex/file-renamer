package renamer

import (
	"os"
	"path/filepath"
	"testing"
)

// makeTestDir creates a temporary directory with the given filenams
func makeTestDir(t *testing.T, files []string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range files {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("failed to create test file %s: %v", name, err)
		}
		f.Close()
	}
	return dir
}
