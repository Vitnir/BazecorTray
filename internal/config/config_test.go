package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v, want os.ErrNotExist", err)
	}
	if cfg.DefaultLayer("linux") != 2 || cfg.Port != "" {
		t.Fatalf("cfg = %+v, want defaults", cfg)
	}
}

func TestLoadValidFile(t *testing.T) {
	path := writeFile(t, `{"port":"/dev/ttyACM0","profiles":{"linux":{"defaultLayer":5}}}`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "/dev/ttyACM0" {
		t.Errorf("Port = %q", cfg.Port)
	}
	if got := cfg.DefaultLayer("linux"); got != 5 {
		t.Errorf("linux layer = %d, want 5", got)
	}
	// Profiles missing in the file keep their defaults.
	if got := cfg.DefaultLayer("darwin"); got != 0 {
		t.Errorf("macos layer = %d, want 0", got)
	}
}

func TestLoadRejectsLayerOutOfRange(t *testing.T) {
	for _, layer := range []string{"-1", "10", "42"} {
		path := writeFile(t, `{"port":"COM3","profiles":{"windows":{"defaultLayer":`+layer+`},"linux":{"defaultLayer":7}}}`)
		cfg, err := Load(path)
		if !errors.Is(err, ErrInvalid) {
			t.Fatalf("layer %s: err = %v, want ErrInvalid", layer, err)
		}
		if got := cfg.DefaultLayer("windows"); got != 2 {
			t.Errorf("layer %s: windows layer = %d, want default 2", layer, got)
		}
		if got := cfg.DefaultLayer("linux"); got != 7 {
			t.Errorf("layer %s: valid linux layer = %d, want 7", layer, got)
		}
		if cfg.Port != "COM3" {
			t.Errorf("layer %s: Port = %q, want COM3", layer, cfg.Port)
		}
	}
}

func TestLoadCorruptFileReturnsDefaults(t *testing.T) {
	cfg, err := Load(writeFile(t, `{"port": "/dev/tty`))
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
	if cfg.Port != "" || cfg.DefaultLayer("linux") != 2 {
		t.Fatalf("cfg = %+v, want defaults", cfg)
	}
}

func TestDefaultLayerUnknownOS(t *testing.T) {
	if got := Default().DefaultLayer("plan9"); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestProfileName(t *testing.T) {
	for goos, want := range map[string]string{"darwin": "macos", "linux": "linux", "windows": "windows"} {
		if got := ProfileName(goos); got != want {
			t.Errorf("ProfileName(%q) = %q, want %q", goos, got, want)
		}
	}
}

func TestSaveWritesAtomicallyWithPrivateMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	cfg := Default()
	cfg.Port = "/dev/ttyACM1"
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Port != cfg.Port {
		t.Errorf("Port = %q, want %q", got.Port, cfg.Port)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("directory contains %d entries, want only config.json (no temporary files)", len(entries))
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Errorf("file mode = %o, want 600", mode)
		}
		dirInfo, err := os.Stat(filepath.Dir(path))
		if err != nil {
			t.Fatal(err)
		}
		if mode := dirInfo.Mode().Perm(); mode != 0o700 {
			t.Errorf("directory mode = %o, want 700", mode)
		}
	}
}

func TestSaveFailsForUnwritableDirectory(t *testing.T) {
	file := writeFile(t, "{}")
	// A path below a regular file cannot be created.
	if err := Save(filepath.Join(file, "config.json"), Default()); err == nil {
		t.Fatal("Save succeeded below a regular file")
	}
}

func TestPathFor(t *testing.T) {
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}
	home := func() (string, error) { return "/home/user", nil }
	noHome := func() (string, error) { return "", errors.New("no home") }

	tests := []struct {
		name    string
		goos    string
		env     map[string]string
		home    func() (string, error)
		want    string
		wantErr bool
	}{
		{"windows", "windows", map[string]string{"APPDATA": `C:\Users\u\AppData\Roaming`}, home,
			filepath.Join(`C:\Users\u\AppData\Roaming`, "BazecorTray", "config.json"), false},
		{"windows without APPDATA", "windows", nil, home, "", true},
		{"xdg", "linux", map[string]string{"XDG_CONFIG_HOME": "/xdg"}, home,
			filepath.Join("/xdg", "bazecortray", "config.json"), false},
		{"relative xdg is ignored", "linux", map[string]string{"XDG_CONFIG_HOME": "rel"}, home,
			filepath.Join("/home/user", ".config", "bazecortray", "config.json"), false},
		{"macos", "darwin", nil, home,
			filepath.Join("/home/user", ".config", "bazecortray", "config.json"), false},
		{"no home", "linux", nil, noHome, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := pathFor(tt.goos, env(tt.env), tt.home)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPathUsesEnvironment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("covered by TestPathFor")
	}
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg-test")
	got, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join("/tmp/xdg-test", "bazecortray", "config.json"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestEnsureCreatesMissingFileOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := Default()
	cfg.Port = "/dev/ttyACM0"
	if err := Ensure(path, cfg); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || got.Port != "/dev/ttyACM0" {
		t.Fatalf("after Ensure: %+v, %v", got, err)
	}
	// An existing file is not overwritten.
	if err := os.WriteFile(path, []byte(`{"port":"COM7"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(path, Default()); err != nil {
		t.Fatal(err)
	}
	if got, _ := Load(path); got.Port != "COM7" {
		t.Fatalf("Ensure overwrote the existing file: %+v", got)
	}
}

func TestEnsureReportsInaccessiblePath(t *testing.T) {
	file := writeFile(t, "{}")
	if err := Ensure(filepath.Join(file, "config.json"), Default()); err == nil {
		t.Fatal("Ensure succeeded below a regular file")
	}
}
