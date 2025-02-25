package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/getlantern/systray"
	"go.bug.st/serial"
)

var cache = NewMemoryCache()

func main() {
	systray.Run(onReady, onExit)
}

func onReady() {
	iconData, err := os.ReadFile("icon.ico")
	if err == nil {
		systray.SetIcon(iconData)
	}

	systray.SetTooltip("Bazecor-CLI")

	mInfo := systray.AddMenuItem("Info", "Bazecor-CLI Info")
	mToggleLayer := systray.AddMenuItem("Toggle Layer", "Switch between 0 and 2")
	mQuit := systray.AddMenuItem("Exit", "Close App")

	response, err := sendSerialCommand("version")
	fmt.Println("Response:", response)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Response:", response)
	}

	go func() {
		for {
			select {
			case <-mToggleLayer.ClickedCh:
				layer, err := getDefaultLayer()
				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				newLayer := "0"
				if layer == "0" {
					newLayer = "2"
				}
				setDefaultLayer(newLayer)
				fmt.Println("Layer set to:", newLayer)

			case <-mInfo.ClickedCh:
				fmt.Println("Bazecor-CLI")
				fmt.Println("Version 1.0.0")
				fmt.Println("Lars Faier")
				fmt.Println("Faier-IT")

			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

// MemoryCache for caching commands
type MemoryCache struct {
	mu    sync.Mutex
	store map[string]string
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{store: make(map[string]string)}
}

func (c *MemoryCache) Get(cmd string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	val, exists := c.store[cmd]
	return val, exists
}

func (c *MemoryCache) Set(cmd string, result string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[cmd] = result
}

func detectSerialPort() (string, error) {
	preferredPort := "/dev/ttyACM0"
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		if _, err := os.Stat(preferredPort); err == nil {
			return preferredPort, nil
		}
	}

	ports, err := serial.GetPortsList()
	if err != nil {
		return "", fmt.Errorf("failed to get serial ports: %v", err)
	}
	if len(ports) == 0 {
		return "", fmt.Errorf("no serial ports found")
	}
	fmt.Println("Available serial ports:", ports)
	return ports[0], nil
}

func sendSerialCommand(command string) (string, error) {
	portName, err := detectSerialPort()
	if err != nil {
		return "", err
	}

	port, err := serial.Open(portName, &serial.Mode{BaudRate: 115200})
	if err != nil {
		return "", fmt.Errorf("failed to open serial port: %v", err)
	}
	defer func(port serial.Port) {
		err := port.Close()
		if err != nil {

		}
	}(port)

	_, err = port.Write([]byte(command + "\n"))
	if err != nil {
		return "", fmt.Errorf("failed to write command: %v", err)
	}
	fmt.Println("Command sent:", command)

	time.Sleep(100 * time.Millisecond)

	response := ""
	buff := make([]byte, 256)

	for {
		n, err := port.Read(buff)
		if err != nil {
			return "", fmt.Errorf("failed to read response: %v", err)
		}
		if n == 0 {
			break
		}

		response += string(buff[:n])

		if len(response) >= 2 && response[len(response)-2:] == "\n." {
			break
		}

		time.Sleep(50 * time.Millisecond)
	}

	if response == "" {
		fmt.Println("No response")
	}
	response = response[:len(response)-2]

	fmt.Println("Device Response:", response)
	return response, nil
}

func getDefaultLayer() (string, error) {
	if result, exists := cache.Get("keymap.defaultLayer"); exists {
		return result, nil
	}

	output, err := sendSerialCommand("keymap.defaultLayer")
	if err != nil {
		return "", err
	}

	cache.Set("keymap.defaultLayer", output)
	return output, nil
}

func setDefaultLayer(layer string) {
	_, err := sendSerialCommand("keymap.defaultLayer " + layer)
	if err != nil {
		fmt.Println("Error setting default layer:", err)
	}
}

func onExit() {
	fmt.Println("Bazecor-CLI shutdown")
}
