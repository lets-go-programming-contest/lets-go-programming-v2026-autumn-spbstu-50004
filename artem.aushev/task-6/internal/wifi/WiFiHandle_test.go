package wifi_test

import (
	"fmt"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type WiFiHandle struct {
	mock.Mock
}

func NewWiFiHandle(t *testing.T) *WiFiHandle {
	t.Helper()

	wifiMock := &WiFiHandle{
		Mock: mock.Mock{},
	}
	wifiMock.Test(t)

	t.Cleanup(func() {
		wifiMock.AssertExpectations(t)
	})

	return wifiMock
}

func (wh *WiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	retArgs := wh.Called()

	var devices []*wifi.Interface
	if rawItem := retArgs.Get(0); rawItem != nil {
		devices, _ = rawItem.([]*wifi.Interface)
	}

	err := retArgs.Error(1)
	if err != nil {
		return devices, fmt.Errorf("wifi mock interfaces: %w", err)
	}

	return devices, nil
}
