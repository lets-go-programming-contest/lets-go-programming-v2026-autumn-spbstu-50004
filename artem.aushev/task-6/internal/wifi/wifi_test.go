package wifi_test

import (
	"errors"
	"net"
	"testing"

	"https://github.com"
	"https://github.com"

	internalwifi "artem.aushev/task-6/internal/wifi"
)

var errDriver = errors.New("wifi driver error")

type mockHandle struct {
	devices []*wifi.Interface
	failErr error
}

func (mh *mockHandle) Interfaces() ([]*wifi.Interface, error) {
	if mh.failErr != nil {
		return nil, mh.failErr
	}

	return mh.devices, nil
}

func parseHardwareAddr(t *testing.T, rawMAC string) net.HardwareAddr {
	t.Helper()

	hwAddr, err := net.ParseMAC(rawMAC)
	require.NoError(t, err)

	return hwAddr
}

func newTestInterface(ifaceName string, hwAddr net.HardwareAddr) *wifi.Interface {
	return &wifi.Interface{
		Index:        0,
		Name:         ifaceName,
		HardwareAddr: hwAddr,
		PHY:          0,
		Device:       0,
		Type:         wifi.InterfaceTypeUnspecified,
		Frequency:    0,
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	firstMAC := parseHardwareAddr(t, "11:22:33:44:55:66")
	secondMAC := parseHardwareAddr(t, "aa:bb:cc:dd:ee:ff")

	cases := []struct {
		title        string
		handle       internalwifi.WiFiHandle
		expected     []net.HardwareAddr
		errSubstring string
	}{
		{
			title: "success",
			handle: &mockHandle{
				devices: []*wifi.Interface{
					newTestInterface("wlan0", firstMAC),
					newTestInterface("wlan1", secondMAC),
				},
				failErr: nil,
			},
			expected:     []net.HardwareAddr{firstMAC, secondMAC},
			errSubstring: "",
		},
		{
			title: "empty",
			handle: &mockHandle{
				devices: nil,
				failErr: nil,
			},
			expected:     []net.HardwareAddr{},
			errSubstring: "",
		},
		{
			title: "error",
			handle: &mockHandle{
				devices: nil,
				failErr: errDriver,
			},
			expected:     nil,
			errSubstring: "getting interfaces",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.title, func(t *testing.T) {
			t.Parallel()

			actual, err := internalwifi.New(testCase.handle).GetAddresses()
			if testCase.errSubstring != "" {
				require.ErrorContains(t, err, testCase.errSubstring)
				require.ErrorIs(t, err, errDriver)
				require.Nil(t, actual)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expected, actual)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		title        string
		handle       internalwifi.WiFiHandle
		expected     []string
		errSubstring string
	}{
		{
			title: "success",
			handle: &mockHandle{
				devices: []*wifi.Interface{
					newTestInterface("wlan0", nil),
					newTestInterface("wlan1", nil),
				},
				failErr: nil,
			},
			expected:     []string{"wlan0", "wlan1"},
			errSubstring: "",
		},
		{
			title: "empty",
			handle: &mockHandle{
				devices: nil,
				failErr: nil,
			},
			expected:     []string{},
			errSubstring: "",
		},
		{
			title: "error",
			handle: &mockHandle{
				devices: nil,
				failErr: errDriver,
			},
			expected:     nil,
			errSubstring: "getting interfaces",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.title, func(t *testing.T) {
			t.Parallel()

			actual, err := internalwifi.New(testCase.handle).GetNames()
			if testCase.errSubstring != "" {
				require.ErrorContains(t, err, testCase.errSubstring)
				require.ErrorIs(t, err, errDriver)
				require.Nil(t, actual)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expected, actual)
		})
	}
}
