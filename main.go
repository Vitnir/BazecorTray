//go:build windows

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

// config holds the selected COM port name
type config struct {
	Port string `json:"port"`
}

const configFile = "bazecor-cli-config.json"

// loadConfig reads and unmarshals the configuration file.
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

// saveConfig writes the configuration to disk with restricted permissions.
func saveConfig(cfg config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, data, 0o600)
}

// portModel implements a Bubbletea model for selecting a serial port.
type portModel struct {
	list   list.Model
	chosen string
	done   bool
}

// initialModel builds the list of available serial ports, including USB details.
func initialModel() portModel {
	portInfos, err := enumerator.GetDetailedPortsList()
	items := make([]list.Item, 0)
	if err == nil && len(portInfos) > 0 {
		for _, port := range portInfos {
			label := port.Name
			if port.IsUSB {
				label = fmt.Sprintf("%s (VID:PID %s:%s, %s)", port.Name, port.VID, port.PID, port.Product)
			}
			items = append(items, listItem(label))
		}
	} else {
		items = append(items, listItem("No serial ports found"))
	}

	lst := list.New(items, list.NewDefaultDelegate(), 50, 12)
	lst.Title = "Select Serial Port for Raise Keyboard"
	return portModel{list: lst}
}

// listItem wraps a string to satisfy the list.Item interface.
type listItem string

func (i listItem) Title() string       { return string(i) }
func (i listItem) Description() string { return "" }
func (i listItem) FilterValue() string { return string(i) }

// Init is called when the Bubbletea program starts.
func (m portModel) Init() tea.Cmd { return nil }

// Update handles key messages: Enter saves, Esc/Q quits.
func (m portModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			selected := m.list.SelectedItem().(listItem)
			// Extract only the port name (e.g., "COM5").
			m.chosen = strings.Fields(string(selected))[0]
			_ = saveConfig(config{Port: m.chosen})
			m.done = true
			return m, tea.Quit
		case "q", "esc":
			return m, tea.Quit
		}
	}

	newList, cmd := m.list.Update(msg)
	m.list = newList
	return m, cmd
}

// View renders the list or a confirmation message once done.
func (m portModel) View() string {
	if m.done {
		return fmt.Sprintf("Saved serial port: %s\n", m.chosen)
	}
	return m.list.View()
}

// detectSerialPort returns a configured port or launches the selection UI.
func detectSerialPort() (string, error) {
	cfg, err := loadConfig()
	if err == nil && cfg.Port != "" {
		return cfg.Port, nil
	}

	program := tea.NewProgram(initialModel())
	if _, err := program.Run(); err != nil {
		return "", fmt.Errorf("failed to run port selector: %w", err)
	}

	cfg, err = loadConfig()
	if err != nil || cfg.Port == "" {
		return "", fmt.Errorf("no serial port configured")
	}
	return cfg.Port, nil
}

// sendSerialCommand opens the serial port, sends a command, and returns its response.
func sendSerialCommand(portName, cmdStr string) (string, error) {
	port, err := serial.Open(portName, &serial.Mode{BaudRate: 115200})
	if err != nil {
		return "", fmt.Errorf("cannot open port %s: %w", portName, err)
	}
	defer port.Close()

	if _, err := port.Write([]byte(cmdStr + "\n")); err != nil {
		return "", fmt.Errorf("write error: %w", err)
	}

	// Allow device to process and respond.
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

func sendCommand(portName, cmdStr string) {
	resp, err := sendSerialCommand(portName, cmdStr)
	if err != nil {
		fmt.Println("Error sending command: "+cmdStr+" due to following error", err)
		os.Exit(1)
	}
	fmt.Println(cmdStr + " Response:")
	fmt.Println(resp)
}

func main() {
	port, err := detectSerialPort()
	if err != nil {
		fmt.Println("Error detecting serial port:", err)
		os.Exit(1)
	}
	fmt.Println("Using serial port:", port)
	sendCommand(port, "version")
	sendCommand(port, "layer.moveTo 2")

}
