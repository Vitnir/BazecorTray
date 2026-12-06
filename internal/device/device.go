// Package device lists serial ports and identifies Dygma keyboards.
package device

import (
	"fmt"
	"strings"

	"go.bug.st/serial/enumerator"
)

// Port describes one serial port.
type Port struct {
	Name    string // device path, for example /dev/ttyACM0 or COM3
	Label   string // human-readable description for menus
	IsDygma bool
}

// IsDygma reports whether a USB device with the given vendor and product ID
// is a Dygma keyboard: every device with Dygma's vendor ID 35ef, and the
// Raise with earlier firmware (1209:2201). The product name is deliberately
// not used, because any device can report an arbitrary name.
func IsDygma(vid, pid string) bool {
	vid, pid = strings.ToLower(vid), strings.ToLower(pid)
	return vid == "35ef" || (vid == "1209" && pid == "2201")
}

// List returns all serial ports of the system.
func List() ([]Port, error) {
	details, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, err
	}
	return fromDetails(details), nil
}

func fromDetails(details []*enumerator.PortDetails) []Port {
	ports := make([]Port, 0, len(details))
	for _, d := range details {
		p := Port{Name: d.Name, Label: d.Name}
		if d.IsUSB {
			p.IsDygma = IsDygma(d.VID, d.PID)
			p.Label = fmt.Sprintf("%s (VID:PID %s:%s, %s)", d.Name, d.VID, d.PID, d.Product)
		}
		ports = append(ports, p)
	}
	return ports
}

// Resolve selects the port to use from the available ports.
//
// The configured port is kept if it is one of the available serial ports.
// Otherwise the first Dygma keyboard is selected. If neither exists, Resolve
// returns "" and false; a configured path that is not an available serial
// port is never returned, so commands are only sent to real serial devices.
// changed reports whether the result differs from configured.
func Resolve(configured string, ports []Port) (port string, changed, ok bool) {
	if configured != "" {
		for _, p := range ports {
			if p.Name == configured {
				return configured, false, true
			}
		}
	}
	for _, p := range ports {
		if p.IsDygma {
			return p.Name, p.Name != configured, true
		}
	}
	return "", configured != "", false
}
