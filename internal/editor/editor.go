// Package editor opens a file in the editor of the desktop.
package editor

import (
	"fmt"
	"os/exec"
	"runtime"
)

// command returns the program and arguments that open path on goos:
//
//   - Linux and other Unix systems: xdg-open, which uses the application
//     the desktop associates with the file type
//   - macOS: open -t, which uses the default text editor
//   - Windows: Notepad, because .json files are often associated with no
//     application or with a web browser
func command(goos, path string) (string, []string) {
	switch goos {
	case "darwin":
		return "open", []string{"-t", path}
	case "windows":
		return "notepad.exe", []string{path}
	default:
		return "xdg-open", []string{path}
	}
}

// Open starts the editor for path and returns without waiting for it to
// close. The path is passed as a single argument, never through a shell.
func Open(path string) error {
	name, args := command(runtime.GOOS, path)
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("cannot start %s: %w", name, err)
	}
	// Reap the process when the editor or the launcher exits.
	go cmd.Wait()
	return nil
}
