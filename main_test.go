package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMissingArgumentPrintsError(t *testing.T) {
	cmd := exec.Command("go", "run", ".")

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run . failed: %v\nOutput: %s", err, output)
	}

	if string(output) != "ERROR\n" {
		t.Fatalf("output = %q; want %q", string(output), "ERROR\n")
	}
}

func TestTooManyArgumentsPrintsError(t *testing.T) {
	cmd := exec.Command("go", "run", ".", "a.txt", "b.txt")

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run . failed: %v\nOutput: %s", err, output)
	}

	if string(output) != "ERROR\n" {
		t.Fatalf("output = %q; want %q", string(output), "ERROR\n")
	}
}

func TestNonExistentFilePrintsError(t *testing.T) {
	cmd := exec.Command("go", "run", ".", "missing-file.txt")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run . failed unexpectedly: %v\nOutput: %s", err, output)
	}

	if string(output) != "ERROR\n" {
		t.Fatalf("output = %q; want %q", string(output), "ERROR\n")
	}
}

func TestValidFilePrintsSolvedBoard(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "sample.txt")
	content := "....\n....\n..##\n..##"
	err := os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	cmd := exec.Command("go", "run", ".", filePath)
	got, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run . failed: %v\nOutput: %s", err, got)
	}
	want := "AA\nAA\n"
	if string(got) != want {
		t.Fatalf("output = %q; want %q", string(got), want)
	}
}

func TestValidFileWithFinalNewLinePrintsSolvedBoard(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "sample.txt")
	content := "....\n....\n..##\n..##\n"
	err := os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	cmd := exec.Command("go", "run", ".", filePath)
	got, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run . failed: %v\nOutput: %s", err, got)
	}
	want := "AA\nAA\n"
	if string(got) != want {
		t.Fatalf("output = %q; want %q", string(got), want)
	}
}

func TestInvalidFilePrintsError(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "sample.txt")
	content := "#..#\n....\n....\n#..#"
	err := os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	cmd := exec.Command("go", "run", ".", filePath)
	got, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run . failed: %v\nOutput: %s", err, got)
	}
	want := "ERROR\n"
	if string(got) != want {
		t.Fatalf("output = %q; want %q", string(got), want)
	}
}
