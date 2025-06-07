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

//go:embed icon.png
var iconPNG []byte

//go:embed icon.ico
var iconICO []byte

type config struct{ Port string }

const (
	configFile   = "bazecortray-config.json"
	retryTimeout = 5 * time.Second
	retryDelay   = 200 * time.Millisecond
)

func loadConfig() (config, error) {
	var cfg config
	b, err := os.ReadFile(configFile)
	if err != nil {
		return cfg, err
	}
	err = json.Unmarshal(b, &cfg)
	return cfg, err
}

func saveConfig(cfg config) error {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, b, 0o600)
}

func enumeratePorts() ([]string, error) {
	infos, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, err
	}
	ports := make([]string, len(infos))
	for i, p := range infos {
		lbl := p.Name
		if p.IsUSB {
			lbl = fmt.Sprintf("%s (VID:PID %s:%s, %s)", p.Name, p.VID, p.PID, p.Product)
		}
		ports[i] = lbl
	}
	return ports, nil
}

func sendSerialCommand(portName, cmdStr string) (string, error) {
	port, err := serial.Open(portName, &serial.Mode{BaudRate: 115200})
	if err != nil {
		return "", fmt.Errorf("cannot open port %s: %w", portName, err)
	}
	defer port.Close()
	if _, err := port.Write([]byte(cmdStr + "\n")); err != nil {
		return "", fmt.Errorf("write error (%s): %w", cmdStr, err)
	}
	time.Sleep(100 * time.Millisecond)
	scanner := bufio.NewScanner(port)
	var sb strings.Builder
	for scanner.Scan() {
		ln := scanner.Text()
		if ln == "." {
			break
		}
		sb.WriteString(ln + "\n")
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read error: %w", err)
	}
	return strings.TrimSpace(sb.String()), nil
}

func sendCommand(port, cmdStr string) {
	start := time.Now()
	for {
		resp, err := sendSerialCommand(port, cmdStr)
		if err == nil {
			if resp != "" {
				fmt.Printf("%s Response:\n%s\n", cmdStr, resp)
			} else {
				fmt.Printf("Command %s executed.\n", cmdStr)
			}
			return
		}
		if strings.Contains(err.Error(), "cannot open port "+port) &&
			time.Since(start) < retryTimeout {
			time.Sleep(retryDelay)
			continue
		}
		fmt.Printf("Error '%s': %v\n", cmdStr, err)
		return
	}
}

func main() {
	systray.Run(onReady, onExit)
}

func onReady() {
	// 1) Load or init config + ports
	cfg, _ := loadConfig()
	ports, _ := enumeratePorts()
	if cfg.Port == "" && len(ports) > 0 {
		cfg.Port = strings.Fields(ports[0])[0]
		_ = saveConfig(cfg)
	}

	// 2) Determine default layer: Win/Linux=2, macOS=0
	currentLayer := 2
	if runtime.GOOS == "darwin" {
		currentLayer = 0
	}

	// 3) Icon & tooltip
	if runtime.GOOS == "windows" {
		systray.SetIcon(iconICO)
	} else {
		systray.SetIcon(iconPNG)
	}
	systray.SetTooltip("Bazecor-CLI")

	// 4) Port submenu
	mPort := systray.AddMenuItem("📟 Select Port", "Choose serial port")
	portItems := make([]*systray.MenuItem, len(ports))
	for i, full := range ports {
		name := strings.Fields(full)[0]
		checked := name == cfg.Port
		portItems[i] = mPort.AddSubMenuItemCheckbox(name, full, checked)
	}

	// 5) Layer submenu
	mLayer := systray.AddMenuItem("🎛️ Select Layer", "Choose active layer")
	layerItems := make([]*systray.MenuItem, 10)
	for i := range layerItems {
		checked := (i == currentLayer)
		layerItems[i] = mLayer.AddSubMenuItemCheckbox(
			fmt.Sprintf("%d", i), "", checked)
	}

	// 6) Info & Quit
	mInfo := systray.AddMenuItem("ℹ️ Info", "Show version & author")
	mQuit := systray.AddMenuItem("🚪 Quit", "Exit Bazecor-CLI")

	// 7) Initial commands
	go sendCommand(cfg.Port, "version")
	go sendCommand(cfg.Port, fmt.Sprintf("layer.moveTo %d", currentLayer))

	// 8) Spawn per-item goroutines

	// Info
	go func() {
		for range mInfo.ClickedCh {
			fmt.Println("Bazecor-CLI")
			fmt.Println("Version 1.0.0")
			fmt.Println("Author: Lars Faier")
		}
	}()

	// Quit
	go func() {
		for range mQuit.ClickedCh {
			systray.Quit()
			return
		}
	}()

	// Ports
	for i, itm := range portItems {
		i, itm := i, itm
		go func() {
			for range itm.ClickedCh {
				// uncheck all
				for _, x := range portItems {
					x.Uncheck()
				}
				itm.Check()
				// switch
				cfg.Port = strings.Fields(ports[i])[0]
				_ = saveConfig(cfg)
				fmt.Println("Port switched to", cfg.Port)
				go sendCommand(cfg.Port, "version")
			}
		}()
	}

	// Layers
	for i, itm := range layerItems {
		i, itm := i, itm
		go func() {
			for range itm.ClickedCh {
				// uncheck old
				layerItems[currentLayer].Uncheck()
				// check new
				itm.Check()
				currentLayer = i
				go sendCommand(cfg.Port, fmt.Sprintf("layer.moveTo %d", i))
			}
		}()
	}
}

func onExit() {}
