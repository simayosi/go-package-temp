package temp_test

import (
	"os"
	"testing"

	"github.com/simayosi/go-package-temp"
)

func TestDir(t *testing.T) {
	path, cleanup, err := temp.Dir("")
	if err != nil {
		t.Fatalf("Dir() error = %v", err)
	}
	defer cleanup()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%q) error = %v", path, err)
	}
	if !info.IsDir() {
		t.Errorf("Stat(%q).IsDir() = false, want true", path)
	}

	// Verify cleanup removes the directory
	cleanup()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("after cleanup, Stat(%q) = %v, want not-exist error", path, err)
	}
}

func TestDirWithPattern(t *testing.T) {
	path, cleanup, err := temp.Dir("myprefix-*")
	if err != nil {
		t.Fatalf("Dir(%q) error = %v", "myprefix-*", err)
	}
	defer cleanup()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%q) error = %v", path, err)
	}
	if !info.IsDir() {
		t.Errorf("Stat(%q).IsDir() = false, want true", path)
	}
}

func TestFile(t *testing.T) {
	f, cleanup, err := temp.File("")
	if err != nil {
		t.Fatalf("File() error = %v", err)
	}
	defer cleanup()

	name := f.Name()
	info, err := os.Stat(name)
	if err != nil {
		t.Fatalf("Stat(%q) error = %v", name, err)
	}
	if info.IsDir() {
		t.Errorf("Stat(%q).IsDir() = true, want false", name)
	}

	// Verify cleanup removes the file
	cleanup()
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		t.Errorf("after cleanup, Stat(%q) = %v, want not-exist error", name, err)
	}
}

func TestFileWithPattern(t *testing.T) {
	f, cleanup, err := temp.File("myprefix-*.txt")
	if err != nil {
		t.Fatalf("File(%q) error = %v", "myprefix-*.txt", err)
	}
	defer cleanup()

	info, err := os.Stat(f.Name())
	if err != nil {
		t.Fatalf("Stat(%q) error = %v", f.Name(), err)
	}
	if info.IsDir() {
		t.Errorf("Stat(%q).IsDir() = true, want false", f.Name())
	}
}
