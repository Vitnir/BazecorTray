// Package config loads, validates and stores the BazecorTray configuration.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// MaxLayer is the highest layer index BazecorTray can select (layers 0 to 9).
const MaxLayer = 9

// Profile holds the settings for one operating system.
type Profile struct {
	DefaultLayer int `json:"defaultLayer"`
}

// Config is the content of config.json.
type Config struct {
	Port     string             `json:"port"`
	Profiles map[string]Profile `json:"profiles"`
}

// Default returns the configuration used when no file exists.
func Default() Config {
	return Config{
		Profiles: map[string]Profile{
			"windows": {DefaultLayer: 2},
			"macos":   {DefaultLayer: 0},
			"linux":   {DefaultLayer: 2},
		},
	}
}

// ProfileName returns the profile key of an operating system as reported by
// runtime.GOOS: "darwin" maps to "macos", all others keep their name.
func ProfileName(goos string) string {
	if goos == "darwin" {
		return "macos"
	}
	return goos
}

// DefaultLayer returns the default layer of the profile for goos. A missing
// profile falls back to the built-in default of that operating system.
func (c Config) DefaultLayer(goos string) int {
	name := ProfileName(goos)
	if p, ok := c.Profiles[name]; ok {
		return p.DefaultLayer
	}
	return Default().Profiles[name].DefaultLayer
}

// ErrInvalid reports a configuration file whose content was rejected. Load
// returns it together with a usable configuration.
var ErrInvalid = errors.New("invalid configuration")

// Path returns the location of config.json:
//
//   - Windows: %APPDATA%\BazecorTray\config.json
//   - other systems: $XDG_CONFIG_HOME/bazecortray/config.json, by default
//     ~/.config/bazecortray/config.json (also on macOS)
func Path() (string, error) {
	return pathFor(runtime.GOOS, os.Getenv, os.UserHomeDir)
}

func pathFor(goos string, getenv func(string) string, home func() (string, error)) (string, error) {
	if goos == "windows" {
		if dir := getenv("APPDATA"); dir != "" {
			return filepath.Join(dir, "BazecorTray", "config.json"), nil
		}
		return "", errors.New("APPDATA is not set")
	}
	if dir := getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, "bazecortray", "config.json"), nil
	}
	h, err := home()
	if err != nil {
		return "", fmt.Errorf("cannot determine the home directory: %w", err)
	}
	return filepath.Join(h, ".config", "bazecortray", "config.json"), nil
}

// Load reads the configuration from path.
//
// A missing file returns the default configuration and an error matching
// os.ErrNotExist. A file that cannot be parsed returns the default
// configuration and an error matching ErrInvalid. Profiles with a layer
// outside 0 to MaxLayer are replaced by their default and reported with
// ErrInvalid; all other values of the file are kept.
func Load(path string) (Config, error) {
	cfg := Default()
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	var file Config
	if err := json.Unmarshal(b, &file); err != nil {
		return cfg, fmt.Errorf("%w: %s: %v", ErrInvalid, path, err)
	}
	cfg.Port = file.Port
	var invalid []error
	for name, p := range file.Profiles {
		if p.DefaultLayer < 0 || p.DefaultLayer > MaxLayer {
			invalid = append(invalid, fmt.Errorf("%w: %s: profile %q: defaultLayer %d is outside 0 to %d",
				ErrInvalid, path, name, p.DefaultLayer, MaxLayer))
			continue
		}
		cfg.Profiles[name] = p
	}
	return cfg, errors.Join(invalid...)
}

// Ensure creates the file at path with cfg if it does not exist yet, so that
// it can be opened in an editor. An existing file is left unchanged.
func Ensure(path string, cfg Config) error {
	_, err := os.Stat(path)
	if err == nil {
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return Save(path, cfg)
}

// Save writes the configuration to path. It writes a temporary file in the
// same directory and renames it, so an interrupted write never leaves a
// truncated config.json behind. The directory is created with mode 0700 and
// the file with mode 0600.
func Save(path string, cfg Config) error {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
