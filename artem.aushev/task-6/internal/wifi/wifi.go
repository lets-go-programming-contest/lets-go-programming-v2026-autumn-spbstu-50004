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

func (ws WiFiService) GetAddresses() ([]net.HardwareAddr, error) {
	devices, err := ws.loadInterfaces()
	if err != nil {
		return nil, err
	}

	macList := make([]net.HardwareAddr, len(devices))
	for idx, dev := range devices {
		macList[idx] = dev.HardwareAddr
	}

	return macList, nil
}

func (ws WiFiService) GetNames() ([]string, error) {
	devices, err := ws.loadInterfaces()
	if err != nil {
		return nil, err
	}

	titleList := make([]string, len(devices))
	for idx, dev := range devices {
		titleList[idx] = dev.Name
	}

	return titleList, nil
}

func (ws WiFiService) loadInterfaces() ([]*wifi.Interface, error) {
	devices, err := ws.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch wifi interfaces: %w", err)
	}

	return devices, nil
}
