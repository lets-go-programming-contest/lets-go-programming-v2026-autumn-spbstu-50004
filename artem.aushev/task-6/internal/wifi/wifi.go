package wifi

import (
	"fmt"
	"net"

	"github.com/mdlayher/wifi"
)

type WiFiHandle interface {
	Interfaces() ([]*wifi.Interface, error)
}

type WiFiService struct {
	WiFi WiFiHandle
}

func New(handle WiFiHandle) WiFiService {
	return WiFiService{WiFi: handle}
}

func (srv WiFiService) GetAddresses() ([]net.HardwareAddr, error) {
	devices, err := srv.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("getting interfaces: %w", err)
	}

	macAddrs := make([]net.HardwareAddr, 0, len(devices))

	for _, device := range devices {
		macAddrs = append(macAddrs, device.HardwareAddr)
	}

	return macAddrs, nil
}

func (srv WiFiService) GetNames() ([]string, error) {
	devices, err := srv.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("getting interfaces: %w", err)
	}

	devNames := make([]string, 0, len(devices))

	for _, device := range devices {
		devNames = append(devNames, device.Name)
	}

	return devNames, nil
}
