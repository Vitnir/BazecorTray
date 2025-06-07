package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/getlantern/systray"
	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

type config struct{ Port string }

//go:embed icon.png
var iconPNG []byte

//go:embed icon.ico
var iconICO []byte

const (
	configFile   = "bazecor-cli-config.json"
	retryTimeout = 5 * time.Second
	retryDelay   = 200 * time.Millisecond
)

// load/save config as before…
func loadConfig() (config, error) {
	var cfg config
	data, err := os.ReadFile(configFile)
	if err != nil {
		return cfg, err
	}
	err = json.Unmarshal(data, &cfg)
	return cfg, err
}

func saveConfig(cfg config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, data, 0600)
}

func enumeratePorts() ([]string, error) {
	infos, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, err
	}
	ports := make([]string, len(infos))
	for i, p := range infos {
		label := p.Name
		if p.IsUSB {
			label = fmt.Sprintf("%s (VID:PID %s:%s, %s)", p.Name, p.VID, p.PID, p.Product)
		}
		ports[i] = label
	}
	return ports, nil
}

func sendSerialCommand(port, cmd string) (string, error) {
	p, err := serial.Open(port, &serial.Mode{BaudRate: 115200})
	if err != nil {
		return "", err
	}
	defer p.Close()
	p.Write([]byte(cmd + "\n"))
	time.Sleep(100 * time.Millisecond)
	s := bufio.NewScanner(p)
	var out strings.Builder
	for s.Scan() {
		ln := s.Text()
		if ln == "." {
			break
		}
		out.WriteString(ln + "\n")
	}
	return strings.TrimSpace(out.String()), s.Err()
}

func sendCommand(port, cmd string) {
	start := time.Now()
	for {
		resp, err := sendSerialCommand(port, cmd)
		if err == nil {
			if resp != "" {
				fmt.Printf("%s Response:\n%s\n", cmd, resp)
			} else {
				fmt.Printf("%s executed.\n", cmd)
			}
			return
		}
		if strings.Contains(err.Error(), "cannot open port "+port) &&
			time.Since(start) < retryTimeout {
			time.Sleep(retryDelay)
			continue
		}
		fmt.Printf("Error '%s': %v\n", cmd, err)
		return
	}
}

func main() {
	systray.Run(onReady, onExit)
}

func onReady() {
	// Load config or default to first port
	cfg, _ := loadConfig()
	ports, _ := enumeratePorts()
	if cfg.Port == "" && len(ports) > 0 {
		cfg.Port = strings.Fields(ports[0])[0]
	}

	// Tray icon
	if runtime.GOOS == "windows" {
		systray.SetIcon(iconICO)
	} else {
		systray.SetIcon(iconPNG)
	}
	systray.SetTooltip("Bazecor-CLI")

	// Port submenu
	mPortRoot := systray.AddMenuItem("📟 Select Port", "")
	portItems := make([]*systray.MenuItem, len(ports))
	for i, full := range ports {
		name := strings.Fields(full)[0] // actual port name
		portItems[i] = mPortRoot.AddSubMenuItemCheckbox(name, full, name == cfg.Port)
	}
	systray.AddSeparator()

	// Layer submenu
	mLayerRoot := systray.AddMenuItem("🎛️ Select Layer", "")
	layerItems := make([]*systray.MenuItem, 10)
	currentLayer := 0 // default; or load from config if you store it
	for i := 0; i < 10; i++ {
		layerItems[i] = mLayerRoot.AddSubMenuItemCheckbox(
			fmt.Sprintf("%d", i), "", i == currentLayer)
	}
	systray.AddSeparator()

	// Info + Quit
	mInfo := systray.AddMenuItem("ℹ️ Info", "Show version & author")
	mQuit := systray.AddMenuItem("🚪 Quit", "Exit the app")

	// Send initial version + default layer
	go sendCommand(cfg.Port, "version")
	go sendCommand(cfg.Port, fmt.Sprintf("layer.moveTo %d", currentLayer))

	// Event loop
	go func() {
		for {
			select {
			case <-mInfo.ClickedCh:
				fmt.Println("Bazecor-CLI\nVersion 1.0.0\nAuthor: Lars Faier")

			case <-mQuit.ClickedCh:
				systray.Quit()
				return

			case <-mPortRoot.ClickedCh:
				// do nothing—only sub-items are actionable

			default:
				// handle port sub-items
				for i, itm := range portItems {
					select {
					case <-itm.ClickedCh:
						// uncheck all, then check the one clicked
						for _, x := range portItems {
							x.Uncheck()
						}
						itm.Check()
						cfg.Port = strings.Fields(ports[i])[0]
						saveConfig(cfg)
						fmt.Println("Switched port to", cfg.Port)
					default:
					}
				}
				// handle layer sub-items
				for i, itm := range layerItems {
					select {
					case <-itm.ClickedCh:
						for _, x := range layerItems {
							x.Uncheck()
						}
						itm.Check()
						currentLayer = i
						go sendCommand(cfg.Port, fmt.Sprintf("layer.moveTo %d", i))
					default:
					}
				}
				time.Sleep(100 * time.Millisecond)
			}
		}
	}()
}

func onExit() {}
