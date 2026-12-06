//go:build unix

package instance

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestSecondInstanceIsRejected(t *testing.T) {
	dir := t.TempDir()
	release, err := acquireIn(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acquireIn(dir); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second acquire: err = %v, want ErrAlreadyRunning", err)
	}
	release()
	release2, err := acquireIn(dir)
	if err != nil {
		t.Fatalf("acquire after release: %v", err)
	}
	release2()
}

func TestSymlinkIsNotFollowed(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "victim")
	if err := os.WriteFile(target, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "bazecortray-"+strconv.Itoa(os.Getuid())+".lock")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := acquireIn(dir); err == nil {
		t.Fatal("acquire followed a symbolic link")
	}
}

func TestMissingDirectory(t *testing.T) {
	if _, err := acquireIn(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("acquire succeeded in a missing directory")
	}
}

func TestAcquireUsesRuntimeDir(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	release, err := Acquire()
	if err != nil {
		t.Fatal(err)
	}
	release()
	t.Setenv("XDG_RUNTIME_DIR", "relative")
	if got := lockDir(); got != os.TempDir() {
		t.Fatalf("lockDir() = %q, want %q for a relative XDG_RUNTIME_DIR", got, os.TempDir())
	}
}
