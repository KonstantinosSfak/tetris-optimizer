package input

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadFileReturnsContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	want := "#...\n#...\n#...\n#...\n"
	err := os.WriteFile(path, []byte(want), 0o600)
	if err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}
	if got != want {
		t.Errorf("ReadFile() = %q, want %q", got, want)
	}
}

func TestReadFileMissingPathReturnsError(t *testing.T) {
	_, err := ReadFile("missing-file.txt")
	if err == nil {
		t.Fatal("ReadFile() error = nil, want non-nil")
	}
}
