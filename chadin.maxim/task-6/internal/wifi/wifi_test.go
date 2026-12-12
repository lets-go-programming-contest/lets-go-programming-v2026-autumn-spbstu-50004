package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/maxchadin/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errWifiInterfaces = errors.New("failed to get wifi interfaces")

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	macFirst, err := net.ParseMAC("00:11:22:33:44:55")
	require.NoError(t, err)

	macSecond, err := net.ParseMAC("aa:bb:cc:dd:ee:ff")
	require.NoError(t, err)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mockHandle := NewMockWiFiHandle(t)
		service := wifi.New(mockHandle)

		interfaces := []*mdwifi.Interface{
			{
				Index:        1,
				Name:         "wlan0",
				HardwareAddr: macFirst,
			},
			{
				Index:        2,
				Name:         "wlan1",
				HardwareAddr: macSecond,
			},
		}

		mockHandle.On("Interfaces").Return(interfaces, nil).Once()

		addrs, err := service.GetAddresses()
		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{macFirst, macSecond}, addrs)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		mockHandle := NewMockWiFiHandle(t)
		service := wifi.New(mockHandle)

		mockHandle.On("Interfaces").Return(nil, errWifiInterfaces).Once()

		addrs, err := service.GetAddresses()
		require.ErrorIs(t, err, errWifiInterfaces)
		require.Nil(t, addrs)
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mockHandle := NewMockWiFiHandle(t)
		service := wifi.New(mockHandle)

		interfaces := []*mdwifi.Interface{
			{
				Index: 1,
				Name:  "wlan0",
			},
			{
				Index: 2,
				Name:  "wlan1",
			},
		}

		mockHandle.On("Interfaces").Return(interfaces, nil).Once()

		names, err := service.GetNames()
		require.NoError(t, err)
		require.Equal(t, []string{"wlan0", "wlan1"}, names)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		mockHandle := NewMockWiFiHandle(t)
		service := wifi.New(mockHandle)

		mockHandle.On("Interfaces").Return(nil, errWifiInterfaces).Once()

		names, err := service.GetNames()
		require.ErrorIs(t, err, errWifiInterfaces)
		require.Nil(t, names)
	})
}
