package main

import (
	"os/exec"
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
