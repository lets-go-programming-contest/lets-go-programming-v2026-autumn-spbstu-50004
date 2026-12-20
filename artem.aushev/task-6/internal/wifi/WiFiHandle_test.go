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

	mockObj := &WiFiHandle{
		Mock: mock.Mock{},
	}
	mockObj.Test(t)

	t.Cleanup(func() {
		mockObj.AssertExpectations(t)
	})

	return mockObj
}

func (wh *WiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	callArgs := wh.Called()

	var result []*wifi.Interface
	if rawVal := callArgs.Get(0); rawVal != nil {
		result, _ = rawVal.([]*wifi.Interface)
	}

	if err := callArgs.Error(1); err != nil {
		return result, fmt.Errorf("mock interfaces call failed: %w", err)
	}

	return result, nil
}
