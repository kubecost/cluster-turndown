package file

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileExists(t *testing.T) {
	dir := t.TempDir()

	regular := filepath.Join(dir, "regular.json")
	if err := os.WriteFile(regular, []byte("{}"), 0644); err != nil {
		t.Fatalf("writing test file: %s", err)
	}

	tests := map[string]struct {
		path     string
		expected bool
	}{
		"regular file":           {path: regular, expected: true},
		"directory":              {path: dir, expected: false},
		"missing file":           {path: filepath.Join(dir, "missing.json"), expected: false},
		"parent is regular file": {path: filepath.Join(regular, "child.json"), expected: false},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if actual := FileExists(tc.path); actual != tc.expected {
				t.Errorf("FileExists(%q) = %t, expected %t", tc.path, actual, tc.expected)
			}
		})
	}
}
