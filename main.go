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
)

//go:embed icon.png
var iconPNG []byte

//go:embed icon.ico
var iconICO []byte

// config holds the selected serial port name (e.g., COM3 or /dev/ttyACM0).
type config struct {
	Port string `json:"port"`
}

const (
	configFile   = "bazecor-cli-config.json"
	retryTimeout = 5 * time.Second
	retryDelay   = 200 * time.Millisecond
)

// loadConfig reads the JSON config file.
func loadConfig() (config, error) {
	var cfg config
	data, err := os.ReadFile(configFile)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// saveConfig writes the config file with 0600 permissions.
func saveConfig(cfg config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, data, 0o600)
}

// detectSerialPort returns a saved port from config.
func detectSerialPort() (string, error) {
	cfg, err := loadConfig()
	if err != nil || cfg.Port == "" {
		return "", fmt.Errorf("no configured serial port; please set bazecor-cli-config.json")
	}
	return cfg.Port, nil
}

// sendSerialCommand writes cmdStr to portName and reads until a single ".".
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
	var respBuilder strings.Builder
	for scanner.Scan() {
		line := scanner.Text()
		if line == "." {
			break
		}
		respBuilder.WriteString(line + "\n")
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read error: %w", err)
	}
	return strings.TrimSpace(respBuilder.String()), nil
}

// sendCommand attempts send with retry on "cannot open port" for retryTimeout.
func sendCommand(portName, cmdStr string) {
	start := time.Now()
	for {
		resp, err := sendSerialCommand(portName, cmdStr)
		if err == nil {
			if resp != "" {
				fmt.Printf("%s Response:\n%s\n", cmdStr, resp)
				return
			} else {
				fmt.Printf("Command %s was successfully executed.\n", cmdStr)
				return
			}

		}
		if strings.Contains(err.Error(), "cannot open port "+portName) {
			if time.Since(start) > retryTimeout {
				fmt.Printf("Error sending '%s': %v (timeout)\n", cmdStr, err)
				return
			}
			time.Sleep(retryDelay)
			continue
		}
		fmt.Printf("Error sending '%s': %v\n", cmdStr, err)
		return
	}
}

// onReady sets up the systray menu and initial commands.
func onReady() {
	// Detect serial port.
	port, err := detectSerialPort()
	if err != nil {
		fmt.Printf("Error detecting serial port: %v\n", err)
	}

	// Set tray icon based on OS.
	if runtime.GOOS == "windows" {
		systray.SetIcon(iconICO)
	} else {
		systray.SetIcon(iconPNG)
	}
	systray.SetTooltip("Bazecor-CLI")

	// Create menu items.
	mInfo := systray.AddMenuItem("Info", "Show application info")
	mChangePort := systray.AddMenuItem("Change Port", "Change serial port in config file")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Exit Bazecor-CLI")

	// Layer items 0-9.
	mLayers := make([]*systray.MenuItem, 10)
	for i := 0; i < 10; i++ {
		label := fmt.Sprintf("Layer %d", i)
		mLayers[i] = systray.AddMenuItem(label, "Set layer to "+label)
	}
	systray.AddSeparator()

	// Immediately send version and default layer.
	go sendCommand(port, "version")
	defaultLayer := "2"
	if runtime.GOOS == "darwin" {
		defaultLayer = "0"
	}
	go sendCommand(port, fmt.Sprintf("layer.moveTo %s", defaultLayer))

	// Listen for menu events.
	go func() {
		for {
			select {
			case <-mInfo.ClickedCh:
				fmt.Println("Bazecor-CLI\nVersion 1.0.0\nLars Faier")

			case <-mChangePort.ClickedCh:
				fmt.Println("To change port, update bazecor-cli-config.json and restart.")

			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			case <-mLayers[0].ClickedCh:
				go sendCommand(port, "layer.moveTo 0")
			case <-mLayers[1].ClickedCh:
				go sendCommand(port, "layer.moveTo 1")
			case <-mLayers[2].ClickedCh:
				go sendCommand(port, "layer.moveTo 2")
			case <-mLayers[3].ClickedCh:
				go sendCommand(port, "layer.moveTo 3")
			case <-mLayers[4].ClickedCh:
				go sendCommand(port, "layer.moveTo 4")
			case <-mLayers[5].ClickedCh:
				go sendCommand(port, "layer.moveTo 5")
			case <-mLayers[6].ClickedCh:
				go sendCommand(port, "layer.moveTo 6")
			case <-mLayers[7].ClickedCh:
				go sendCommand(port, "layer.moveTo 7")
			case <-mLayers[8].ClickedCh:
				go sendCommand(port, "layer.moveTo 8")
			case <-mLayers[9].ClickedCh:
				go sendCommand(port, "layer.moveTo 9")
			}
		}
	}()
}

// onExit cleans up resources on quit.
func onExit() {}

func main() {
	systray.Run(onReady, onExit)
}
