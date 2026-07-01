// Package input reads raw input files for the CLI.
package input

import (
	"os"
)

// ReadFile returns the raw contents of the file at path.
func ReadFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
