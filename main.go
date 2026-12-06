package main

import (
	"bufio"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"

	"BazecorTray/internal/config"
	"BazecorTray/internal/device"
	"BazecorTray/internal/editor"
	"BazecorTray/internal/focus"
	"BazecorTray/internal/instance"

	"fyne.io/systray"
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

// maxStatusLength limits text from the keyboard shown in the tray menu.
const maxStatusLength = 40

var (
	configPath string
	keyboard   = focus.NewClient(focus.OpenSerial)
)

func init() {
	log.SetFlags(0)
	log.SetPrefix("bazecortray: ")
}

// loadConfig reads the configuration and logs rejected content. A missing
// file is not reported; the defaults apply.
func loadConfig() config.Config {
	if configPath == "" {
		return config.Default()
	}
	cfg, err := config.Load(configPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("%v; using defaults for the affected settings", err)
	}
	return cfg
}

func saveConfig(cfg config.Config) {
	if configPath == "" {
		return
	}
	if err := config.Save(configPath, cfg); err != nil {
		log.Printf("cannot save config: %v", err)
	}
}

// resolvePort selects the port to use (see device.Resolve) and stores a
// changed selection. It reports whether a port is available.
func resolvePort(cfg *config.Config) bool {
	ports, err := device.List()
	if err != nil {
		log.Printf("cannot list serial ports: %v", err)
		return false
	}
	port, changed, ok := device.Resolve(cfg.Port, ports)
	if changed {
		if ok {
			log.Printf("using Dygma keyboard on %s", port)
		} else {
			log.Printf("configured port %s is not available and no Dygma keyboard was found", cfg.Port)
		}
		cfg.Port = port
		if ok {
			saveConfig(*cfg)
		}
	}
	return ok
}

// ---------------------------------------------------------------------------
// CLI modes
// ---------------------------------------------------------------------------

func runSetup() {
	fmt.Print("\n🔧 BazecorTray Setup\n\n")

	ports, err := device.List()
	if err != nil || len(ports) == 0 {
		fmt.Println("❌ Error: No serial ports found. Please connect your keyboard.")
		os.Exit(1)
	}

	fmt.Println("Available ports:")
	for i, p := range ports {
		mark := ""
		if p.IsDygma {
			mark = "  ← Dygma"
		}
		fmt.Printf("  %d) %s%s\n", i+1, focus.DisplayText(p.Label, 120), mark)
	}
	fmt.Printf("\nSelect port [1-%d]: ", len(ports))

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')

	var choice int
	if _, err := fmt.Sscanf(strings.TrimSpace(input), "%d", &choice); err != nil || choice < 1 || choice > len(ports) {
		fmt.Println("❌ Invalid selection.")
		os.Exit(1)
	}
	if configPath == "" {
		fmt.Println("❌ Cannot determine the configuration directory.")
		os.Exit(1)
	}

	cfg := loadConfig() // keep existing profiles
	cfg.Port = ports[choice-1].Name
	if err := config.Save(configPath, cfg); err != nil {
		fmt.Printf("❌ Error saving config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Port set to %s\n", cfg.Port)
	fmt.Printf("✓ Config saved to %s\n", configPath)
	fmt.Print("\n✓ Setup complete! Run 'bazecortray' to start.\n\n")
}

// runCheck is the one-shot connectivity test: can we reach the keyboard and
// does it answer? Exit code 0 on success, 1 otherwise.
func runCheck() {
	cfg := loadConfig()
	if !resolvePort(&cfg) {
		fmt.Println("❌ No Dygma keyboard found and no available port configured.")
		os.Exit(1)
	}
	resp, err := keyboard.Command(cfg.Port, "version")
	if err != nil {
		fmt.Printf("❌ %s: %v\n", cfg.Port, err)
		os.Exit(1)
	}
	fmt.Printf("✓ %s answers: %s\n", cfg.Port, focus.DisplayText(resp, maxStatusLength))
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

	if *showVersion {
		fmt.Println("BazecorTray", appVersion)
		return
	}

	var err error
	if configPath, err = config.Path(); err != nil {
		log.Printf("settings are not saved: %v", err)
	}

	switch {
	case *setup:
		runSetup()
		return
	case *check:
		runCheck()
		return
	}

	release, err := instance.Acquire()
	if errors.Is(err, instance.ErrAlreadyRunning) {
		log.Print(err)
		return
	}
	if err != nil {
		log.Printf("single-instance check not available: %v", err)
	} else {
		defer release()
	}

	cfg := loadConfig()
	if !resolvePort(&cfg) && cfg.Port == "" {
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

	cfg := loadConfig()
	resolvePort(&cfg)
	ports, err := device.List()
	if err != nil {
		log.Printf("cannot list serial ports: %v", err)
	}

	var mu sync.Mutex // guards cfg and currentLayer
	currentLayer := cfg.DefaultLayer(runtime.GOOS)

	if runtime.GOOS == "windows" {
		systray.SetIcon(iconICO)
	} else {
		systray.SetIcon(iconPNG)
	}
	systray.SetTooltip("BazecorTray")

	// Status line: shows keyboard reachability. Click = reload the
	// configuration, re-check the keyboard and re-apply the layer.
	mStatus := systray.AddMenuItem("⏳ Connecting…", "Click to reload the configuration and reconnect")
	systray.AddSeparator()

	layerItems := make([]*systray.MenuItem, config.MaxLayer+1)
	for i := range layerItems {
		layerItems[i] = systray.AddMenuItemCheckbox(fmt.Sprintf("🎛️ Layer %d", i), "", i == currentLayer)
	}
	systray.AddSeparator()

	mPort := systray.AddMenuItem("📟 Select Port", "Choose serial port")
	portItems := make([]*systray.MenuItem, len(ports))
	for i, p := range ports {
		portItems[i] = mPort.AddSubMenuItemCheckbox(p.Name, focus.DisplayText(p.Label, 120), p.Name == cfg.Port)
	}

	mEdit := systray.AddMenuItem("⚙️ Edit Configuration…", "Open config.json in the editor; click the status line to apply changes")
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
		ver, err := keyboard.Command(port, "version")
		if err != nil {
			log.Printf("%s not reachable: %v", port, err)
			mStatus.SetTitle("⚠️ Keyboard not reachable – retry")
			systray.SetTooltip("BazecorTray – keyboard not reachable")
			return
		}
		ver = focus.DisplayText(ver, maxStatusLength)
		log.Printf("connected to %s (%s)", port, ver)
		mStatus.SetTitle("⌨️ " + ver)
		systray.SetTooltip(fmt.Sprintf("BazecorTray – Layer %d", layer))
		if _, err := keyboard.Command(port, fmt.Sprintf("layer.moveTo %d", layer)); err != nil {
			log.Printf("layer.moveTo %d: %v", layer, err)
		}
	}

	go connect()

	go func() {
		for range mStatus.ClickedCh {
			mu.Lock()
			fresh := loadConfig()
			if d := fresh.DefaultLayer(runtime.GOOS); d != cfg.DefaultLayer(runtime.GOOS) {
				log.Printf("default layer changed to %d", d)
				layerItems[currentLayer].Uncheck()
				layerItems[d].Check()
				currentLayer = d
			}
			cfg = fresh
			resolvePort(&cfg)
			for i, itm := range portItems {
				if ports[i].Name == cfg.Port {
					itm.Check()
				} else {
					itm.Uncheck()
				}
			}
			mu.Unlock()
			go connect()
		}
	}()

	go func() {
		for range mEdit.ClickedCh {
			if configPath == "" {
				log.Print("cannot edit the configuration: its location is unknown")
				continue
			}
			mu.Lock()
			current := cfg
			mu.Unlock()
			if err := config.Ensure(configPath, current); err != nil {
				log.Printf("cannot create %s: %v", configPath, err)
				continue
			}
			if err := editor.Open(configPath); err != nil {
				log.Printf("cannot open %s: %v", configPath, err)
			}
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
				saveConfig(cfg)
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
					if _, err := keyboard.Command(port, fmt.Sprintf("layer.moveTo %d", i)); err != nil {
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
