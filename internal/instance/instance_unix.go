//go:build unix

package instance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

func acquire() (func(), error) {
	return acquireIn(lockDir())
}

// lockDir returns the per-user runtime directory ($XDG_RUNTIME_DIR, mode 0700
// on systemd systems). Without it, the system temporary directory is used;
// on macOS that directory is already per user.
func lockDir() string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); filepath.IsAbs(dir) {
		return dir
	}
	return os.TempDir()
}

func acquireIn(dir string) (func(), error) {
	path := filepath.Join(dir, "bazecortray-"+strconv.Itoa(os.Getuid())+".lock")
	// O_NOFOLLOW: a symbolic link planted at this path is not followed.
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, fmt.Errorf("cannot open lock file %s: %w", path, err)
	}
	// In a shared directory another user could have created the file first.
	var st syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &st); err != nil {
		f.Close()
		return nil, fmt.Errorf("cannot inspect lock file %s: %w", path, err)
	}
	if int(st.Uid) != os.Getuid() {
		f.Close()
		return nil, fmt.Errorf("lock file %s belongs to another user", path)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrAlreadyRunning
		}
		return nil, fmt.Errorf("cannot lock %s: %w", path, err)
	}
	return func() { f.Close() }, nil
}
