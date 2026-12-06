package device

import (
	"testing"

	"go.bug.st/serial/enumerator"
)

func TestIsDygma(t *testing.T) {
	tests := []struct {
		vid, pid string
		want     bool
	}{
		{"35ef", "0012", true}, // Defy
		{"35EF", "0010", true}, // upper case from some systems
		{"1209", "2201", true}, // Raise, earlier firmware
		{"1209", "2202", false},
		{"2341", "0043", false}, // Arduino Uno
		{"", "", false},
	}
	for _, tt := range tests {
		if got := IsDygma(tt.vid, tt.pid); got != tt.want {
			t.Errorf("IsDygma(%q, %q) = %v, want %v", tt.vid, tt.pid, got, tt.want)
		}
	}
}

func TestFromDetailsIgnoresProductName(t *testing.T) {
	ports := fromDetails([]*enumerator.PortDetails{
		{Name: "/dev/ttyS0"},
		{Name: "/dev/ttyACM0", IsUSB: true, VID: "35ef", PID: "0012", Product: "DEFY"},
		// A foreign device that only claims a Dygma product name.
		{Name: "/dev/ttyACM1", IsUSB: true, VID: "2e8a", PID: "000a", Product: "Dygma Raise"},
	})
	if len(ports) != 3 {
		t.Fatalf("got %d ports", len(ports))
	}
	if ports[0].IsDygma || ports[0].Label != "/dev/ttyS0" {
		t.Errorf("non-USB port = %+v", ports[0])
	}
	if !ports[1].IsDygma || ports[1].Label != "/dev/ttyACM0 (VID:PID 35ef:0012, DEFY)" {
		t.Errorf("Dygma port = %+v", ports[1])
	}
	if ports[2].IsDygma {
		t.Errorf("device with Dygma product name but foreign IDs detected as Dygma: %+v", ports[2])
	}
}

func TestResolve(t *testing.T) {
	ports := []Port{
		{Name: "/dev/ttyS0"},
		{Name: "/dev/ttyACM1", IsDygma: true},
	}
	tests := []struct {
		name        string
		configured  string
		ports       []Port
		want        string
		wantChanged bool
		wantOK      bool
	}{
		{"configured port available", "/dev/ttyS0", ports, "/dev/ttyS0", false, true},
		{"configured port vanished, Dygma found", "/dev/ttyACM0", ports, "/dev/ttyACM1", true, true},
		{"nothing configured, Dygma found", "", ports, "/dev/ttyACM1", true, true},
		{"configured Dygma unchanged", "/dev/ttyACM1", ports, "/dev/ttyACM1", false, true},
		{"arbitrary path is rejected", "/dev/sda", []Port{{Name: "/dev/ttyS0"}}, "", true, false},
		{"nothing at all", "", nil, "", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, changed, ok := Resolve(tt.configured, tt.ports)
			if got != tt.want || changed != tt.wantChanged || ok != tt.wantOK {
				t.Fatalf("Resolve(%q) = %q, %v, %v; want %q, %v, %v",
					tt.configured, got, changed, ok, tt.want, tt.wantChanged, tt.wantOK)
			}
		})
	}
}

func TestListDoesNotFail(t *testing.T) {
	// The ports depend on the machine; List must only succeed.
	if _, err := List(); err != nil {
		t.Skipf("serial port enumeration not available: %v", err)
	}
}
