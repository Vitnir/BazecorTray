package editor

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestCommand(t *testing.T) {
	path := "/home/user/.config/bazecortray/config file.json"
	tests := []struct {
		goos     string
		wantName string
		wantArgs []string
	}{
		{"linux", "xdg-open", []string{path}},
		{"freebsd", "xdg-open", []string{path}},
		{"darwin", "open", []string{"-t", path}},
		{"windows", "notepad.exe", []string{path}},
	}
	for _, tt := range tests {
		name, args := command(tt.goos, path)
		if name != tt.wantName || !reflect.DeepEqual(args, tt.wantArgs) {
			t.Errorf("command(%q) = %q %q, want %q %q", tt.goos, name, args, tt.wantName, tt.wantArgs)
		}
	}
}

func TestOpenReportsMissingProgram(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // no editor or launcher available
	if err := Open("/nonexistent/config.json"); err == nil {
		t.Fatal("Open succeeded without a launcher in PATH")
	}
}

func TestOpenStartsLauncher(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses a replacement xdg-open")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xdg-open"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if err := Open("/tmp/config.json"); err != nil {
		t.Fatal(err)
	}
}
