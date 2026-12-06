package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/getlantern/systray"
	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

//go:embed icon.png
var iconPNG []byte

//go:embed icon.ico
var iconICO []byte

// appVersion is set at build time by the release workflow:
//
//	go build -ldflags "-X main.appVersion=1.2.0"
//
// Local builds without this flag report "dev".
var appVersion = "dev"

type Profile struct {
	DefaultLayer int `json:"defaultLayer"`
}

type Config struct {
	Port     string             `json:"port"`
	Profiles map[string]Profile `json:"profiles"`
}

const (
	retryTimeout   = 5 * time.Second
	retryDelay     = 200 * time.Millisecond
	readTimeout    = 2 * time.Second
	readPollPeriod = 100 * time.Millisecond
)

var (
	configFile string
	// serialMu serialises all access to the keyboard so concurrent menu
	// clicks never fight over the port.
	serialMu sync.Mutex
)

func init() {
	configFile = getConfigPath()
	log.SetFlags(0)
	log.SetPrefix("bazecortray: ")
}

func getConfigPath() string {
	var dir string
	if runtime.GOOS == "windows" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = os.ExpandEnv("$USERPROFILE")
		}
		dir = filepath.Join(appData, "BazecorTray")
	} else {
		configDir := os.Getenv("XDG_CONFIG_HOME")
		if configDir == "" {
			configDir = filepath.Join(os.Getenv("HOME"), ".config")
		}
		dir = filepath.Join(configDir, "bazecortray")
	}
	_ = os.MkdirAll(dir, 0o700)
	return filepath.Join(dir, "config.json")
}

func osProfileName() string {
	if runtime.GOOS == "darwin" {
		return "macos"
	}
	return runtime.GOOS
}

func defaultConfig() Config {
	return Config{
		Profiles: map[string]Profile{
			"windows": {DefaultLayer: 2},
			"macos":   {DefaultLayer: 0},
			"linux":   {DefaultLayer: 2},
		},
	}
}

func loadConfig() (Config, error) {
	cfg := defaultConfig()
	b, err := os.ReadFile(configFile)
	if err != nil {
		return cfg, err
	}
	err = json.Unmarshal(b, &cfg)
	return cfg, err
}

func saveConfig(cfg Config) error {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, b, 0o600)
}

// ---------------------------------------------------------------------------
// Port discovery
// ---------------------------------------------------------------------------

type portInfo struct {
	Name  string
	Label string
	Dygma bool
}

// isDygma recognises Dygma keyboards (Raise, Defy, ...) by USB vendor id
// or product name.
func isDygma(p *enumerator.PortDetails) bool {
	if !p.IsUSB {
		return false
	}
	vid := strings.ToLower(p.VID)
	pid := strings.ToLower(p.PID)
	if vid == "35ef" || (vid == "1209" && pid == "2201") {
		return true
	}
	prod := strings.ToLower(p.Product)
	return strings.Contains(prod, "dygma") || strings.Contains(prod, "raise") || strings.Contains(prod, "defy")
}

func listPorts() ([]portInfo, error) {
	infos, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, err
	}
	ports := make([]portInfo, 0, len(infos))
	for _, p := range infos {
		pi := portInfo{Name: p.Name, Label: p.Name, Dygma: isDygma(p)}
		if p.IsUSB {
			pi.Label = fmt.Sprintf("%s (VID:PID %s:%s, %s)", p.Name, p.VID, p.PID, p.Product)
		}
		ports = append(ports, pi)
	}
	return ports, nil
}

// findDygmaPort returns the first port that looks like a Dygma keyboard.
func findDygmaPort() (string, bool) {
	ports, err := listPorts()
	if err != nil {
		return "", false
	}
	for _, p := range ports {
		if p.Dygma {
			return p.Name, true
		}
	}
	return "", false
}

// resolvePort makes sure cfg.Port points to an existing keyboard. If the
// configured port vanished (e.g. ttyACM0 → ttyACM1 after replug) or none is
// set, it falls back to auto-detection and persists the result.
func resolvePort(cfg *Config) bool {
	if cfg.Port != "" {
		if ports, err := listPorts(); err == nil {
			for _, p := range ports {
				if p.Name == cfg.Port {
					return true
				}
			}
		}
	}
	if name, ok := findDygmaPort(); ok {
		if name != cfg.Port {
			log.Printf("auto-detected Dygma keyboard on %s", name)
			cfg.Port = name
			if err := saveConfig(*cfg); err != nil {
				log.Printf("cannot save config: %v", err)
			}
		}
		return true
	}
	return cfg.Port != ""
}

// ---------------------------------------------------------------------------
// Serial protocol
// ---------------------------------------------------------------------------

var errBusy = errors.New("port busy")

// sendSerialCommand sends one command and reads the reply until the Dygma
// end-of-response marker "." or until readTimeout elapses. It never blocks
// forever.
func sendSerialCommand(portName, cmdStr string) (string, error) {
	port, err := serial.Open(portName, &serial.Mode{BaudRate: 115200})
	if err != nil {
		return "", fmt.Errorf("%w: cannot open %s: %v", errBusy, portName, err)
	}
	defer port.Close()
	if err := port.SetReadTimeout(readPollPeriod); err != nil {
		return "", err
	}
	if _, err := port.Write([]byte(cmdStr + "\n")); err != nil {
		return "", fmt.Errorf("write error (%s): %w", cmdStr, err)
	}

	var raw strings.Builder
	buf := make([]byte, 256)
	deadline := time.Now().Add(readTimeout)
	for time.Now().Before(deadline) {
		n, err := port.Read(buf)
		if err != nil {
			return "", fmt.Errorf("read error: %w", err)
		}
		raw.Write(buf[:n])
		if resp, done := parseResponse(raw.String()); done {
			return resp, nil
		}
	}
	return "", fmt.Errorf("timeout waiting for reply to %q", cmdStr)
}

// parseResponse returns the reply body once the terminating "." line arrived.
func parseResponse(s string) (string, bool) {
	var lines []string
	sc := bufio.NewScanner(strings.NewReader(s))
	for sc.Scan() {
		ln := strings.TrimRight(sc.Text(), "\r")
		if ln == "." {
			return strings.TrimSpace(strings.Join(lines, "\n")), true
		}
		lines = append(lines, ln)
	}
	return "", false
}

// command sends cmdStr, retrying while the port is busy (e.g. Bazecor has it
// open). All calls are serialised.
func command(portName, cmdStr string) (string, error) {
	serialMu.Lock()
	defer serialMu.Unlock()
	start := time.Now()
	for {
		resp, err := sendSerialCommand(portName, cmdStr)
		if err == nil || !errors.Is(err, errBusy) || time.Since(start) >= retryTimeout {
			return resp, err
		}
		time.Sleep(retryDelay)
	}
}

// ---------------------------------------------------------------------------
// CLI modes
// ---------------------------------------------------------------------------

func runSetup() {
	fmt.Print("\n🔧 BazecorTray Setup\n\n")

	ports, err := listPorts()
	if err != nil || len(ports) == 0 {
		fmt.Println("❌ Error: No serial ports found. Please connect your keyboard.")
		os.Exit(1)
	}

	fmt.Println("Available ports:")
	for i, p := range ports {
		mark := ""
		if p.Dygma {
			mark = "  ← Dygma"
		}
		fmt.Printf("  %d) %s%s\n", i+1, p.Label, mark)
	}
	fmt.Printf("\nSelect port [1-%d]: ", len(ports))

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')

	var choice int
	if _, err := fmt.Sscanf(strings.TrimSpace(input), "%d", &choice); err != nil || choice < 1 || choice > len(ports) {
		fmt.Println("❌ Invalid selection.")
		os.Exit(1)
	}

	cfg, _ := loadConfig() // keep existing profiles
	cfg.Port = ports[choice-1].Name
	if err := saveConfig(cfg); err != nil {
		fmt.Printf("❌ Error saving config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Port set to %s\n", cfg.Port)
	fmt.Printf("✓ Config saved to %s\n", configFile)
	fmt.Print("\n✓ Setup complete! Run 'bazecortray' to start.\n\n")
}

// runCheck is the one-shot connectivity test: can we reach the keyboard and
// does it answer? Exit code 0 on success, 1 otherwise.
func runCheck() {
	cfg, _ := loadConfig()
	if !resolvePort(&cfg) {
		fmt.Println("❌ No Dygma keyboard found and no port configured.")
		os.Exit(1)
	}
	resp, err := command(cfg.Port, "version")
	if err != nil {
		fmt.Printf("❌ %s: %v\n", cfg.Port, err)
		os.Exit(1)
	}
	fmt.Printf("✓ %s answers: %s\n", cfg.Port, resp)
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func main() {
	setup := flag.Bool("setup", false, "interactively choose the serial port")
	check := flag.Bool("check", false, "test the connection to the keyboard and exit")
	showVersion := flag.Bool("version", false, "print the BazecorTray version and exit")
	flag.Parse()

	switch {
	case *showVersion:
		fmt.Println("BazecorTray", appVersion)
		return
	case *setup:
		runSetup()
		return
	case *check:
		runCheck()
		return
	}

	cfg, err := loadConfig()
	if (err != nil || cfg.Port == "") && !resolvePort(&cfg) {
		// No keyboard detected. Only prompt when a human is attached;
		// as a background service we just start and let the user pick.
		if isTerminal(os.Stdin) {
			fmt.Print("⚠️  No configuration found. Starting setup...\n\n")
			runSetup()
		} else {
			log.Printf("no keyboard detected, starting without port")
		}
	}

	systray.Run(onReady, func() {})
}

// ---------------------------------------------------------------------------
// Tray
// ---------------------------------------------------------------------------

func onReady() {
	setupSignalHandler()

	cfg, _ := loadConfig()
	resolvePort(&cfg)
	ports, _ := listPorts()

	var mu sync.Mutex // guards cfg and currentLayer
	currentLayer := cfg.Profiles[osProfileName()].DefaultLayer

	if runtime.GOOS == "windows" {
		systray.SetIcon(iconICO)
	} else {
		systray.SetIcon(iconPNG)
	}
	systray.SetTooltip("BazecorTray")

	// Status line: shows keyboard reachability. Click = re-check & re-apply layer.
	mStatus := systray.AddMenuItem("⏳ Connecting…", "Click to reconnect")
	systray.AddSeparator()

	layerItems := make([]*systray.MenuItem, 10)
	for i := range layerItems {
		layerItems[i] = systray.AddMenuItemCheckbox(fmt.Sprintf("🎛️ Layer %d", i), "", i == currentLayer)
	}
	systray.AddSeparator()

	mPort := systray.AddMenuItem("📟 Select Port", "Choose serial port")
	portItems := make([]*systray.MenuItem, len(ports))
	for i, p := range ports {
		portItems[i] = mPort.AddSubMenuItemCheckbox(p.Name, p.Label, p.Name == cfg.Port)
	}

	mInfo := systray.AddMenuItem(fmt.Sprintf("ℹ️ BazecorTray %s", appVersion), "by Lars Faier")
	mInfo.Disable()
	mQuit := systray.AddMenuItem("🚪 Quit", "Exit BazecorTray")

	// connect checks the keyboard and applies the current layer. Runs
	// sequentially so both commands never race for the port.
	connect := func() {
		mu.Lock()
		port, layer := cfg.Port, currentLayer
		mu.Unlock()
		if port == "" {
			mStatus.SetTitle("⚠️ No keyboard – select a port")
			systray.SetTooltip("BazecorTray – no keyboard")
			return
		}
		mStatus.SetTitle("⏳ Connecting…")
		ver, err := command(port, "version")
		if err != nil {
			log.Printf("%s not reachable: %v", port, err)
			mStatus.SetTitle("⚠️ Keyboard not reachable – retry")
			systray.SetTooltip("BazecorTray – keyboard not reachable")
			return
		}
		ver = strings.SplitN(ver, "\n", 2)[0]
		log.Printf("connected to %s (%s)", port, ver)
		mStatus.SetTitle("⌨️ " + ver)
		systray.SetTooltip(fmt.Sprintf("BazecorTray – Layer %d", layer))
		if _, err := command(port, fmt.Sprintf("layer.moveTo %d", layer)); err != nil {
			log.Printf("layer.moveTo %d: %v", layer, err)
		}
	}

	go connect()

	go func() {
		for range mStatus.ClickedCh {
			mu.Lock()
			resolvePort(&cfg)
			mu.Unlock()
			go connect()
		}
	}()

	go func() {
		<-mQuit.ClickedCh
		systray.Quit()
	}()

	for i, itm := range portItems {
		go func() {
			for range itm.ClickedCh {
				for _, x := range portItems {
					x.Uncheck()
				}
				itm.Check()
				mu.Lock()
				cfg.Port = ports[i].Name
				_ = saveConfig(cfg)
				mu.Unlock()
				log.Printf("port switched to %s", ports[i].Name)
				go connect()
			}
		}()
	}

	for i, itm := range layerItems {
		go func() {
			for range itm.ClickedCh {
				mu.Lock()
				layerItems[currentLayer].Uncheck()
				itm.Check()
				currentLayer = i
				port := cfg.Port
				mu.Unlock()
				systray.SetTooltip(fmt.Sprintf("BazecorTray – Layer %d", i))
				go func() {
					if _, err := command(port, fmt.Sprintf("layer.moveTo %d", i)); err != nil {
						log.Printf("layer.moveTo %d: %v", i, err)
					}
				}()
			}
		}()
	}
}

func setupSignalHandler() {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		systray.Quit()
	}()
}
