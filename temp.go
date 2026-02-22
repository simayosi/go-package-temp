// Package temp provides utilities for creating temporary files and directories
// that are automatically cleaned up when no longer needed.
package temp

import (
	"os"
)

// Dir creates a new temporary directory and returns its path along with a
// cleanup function that removes the directory and all its contents.
// If pattern is empty, a default pattern is used.
func Dir(pattern string) (path string, cleanup func(), err error) {
	path, err = os.MkdirTemp("", pattern)
	if err != nil {
		return "", func() {}, err
	}
	return path, func() { os.RemoveAll(path) }, nil
}

// File creates a new temporary file and returns it along with a cleanup
// function that closes and removes the file.
// If pattern is empty, a default pattern is used.
func File(pattern string) (f *os.File, cleanup func(), err error) {
	f, err = os.CreateTemp("", pattern)
	if err != nil {
		return nil, func() {}, err
	}
	name := f.Name()
	return f, func() {
		f.Close()
		os.Remove(name)
	}, nil
}
