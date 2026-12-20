package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	svcwifi "artem.aushev/task-6/internal/wifi"
)

var errDriverFailure = errors.New("nl80211 driver failure")

type stubWiFiHandle struct {
	devices []*wifi.Interface
	failErr error
}

func (sh *stubWiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	if sh.failErr != nil {
		return nil, sh.failErr
	}

	return sh.devices, nil
}

func mustParseHardwareAddr(t *testing.T, macStr string) net.HardwareAddr {
	t.Helper()

	hwAddr, err := net.ParseMAC(macStr)
	require.NoError(t, err)

	return hwAddr
}

func makeInterface(ifaceName string, hwAddr net.HardwareAddr) *wifi.Interface {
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

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	firstAddr := mustParseHardwareAddr(t, "aa:bb:cc:11:22:33")
	secondAddr := mustParseHardwareAddr(t, "dd:ee:ff:44:55:66")

	cases := []struct {
		title       string
		provider    svcwifi.WiFiHandle
		expected    []net.HardwareAddr
		errContains string
	}{
		{
			title: "multiple_interfaces",
			provider: &stubWiFiHandle{
				devices: []*wifi.Interface{
					makeInterface("wlp2s0", firstAddr),
					makeInterface("wlp3s0", secondAddr),
				},
				failErr: nil,
			},
			expected:    []net.HardwareAddr{firstAddr, secondAddr},
			errContains: "",
		},
		{
			title: "no_interfaces",
			provider: &stubWiFiHandle{
				devices: nil,
				failErr: nil,
			},
			expected:    []net.HardwareAddr{},
			errContains: "",
		},
		{
			title: "driver_error",
			provider: &stubWiFiHandle{
				devices: nil,
				failErr: errDriverFailure,
			},
			expected:    nil,
			errContains: "failed to fetch wifi interfaces",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.title, func(t *testing.T) {
			t.Parallel()

			actual, err := svcwifi.New(testCase.provider).GetAddresses()
			if testCase.errContains != "" {
				require.ErrorContains(t, err, testCase.errContains)
				require.ErrorIs(t, err, errDriverFailure)
				require.Nil(t, actual)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expected, actual)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		title       string
		provider    svcwifi.WiFiHandle
		expected    []string
		errContains string
	}{
		{
			title: "multiple_interfaces",
			provider: &stubWiFiHandle{
				devices: []*wifi.Interface{
					makeInterface("wlp2s0", nil),
					makeInterface("wlp3s0", nil),
				},
				failErr: nil,
			},
			expected:    []string{"wlp2s0", "wlp3s0"},
			errContains: "",
		},
		{
			title: "no_interfaces",
			provider: &stubWiFiHandle{
				devices: nil,
				failErr: nil,
			},
			expected:    []string{},
			errContains: "",
		},
		{
			title: "driver_error",
			provider: &stubWiFiHandle{
				devices: nil,
				failErr: errDriverFailure,
			},
			expected:    nil,
			errContains: "failed to fetch wifi interfaces",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.title, func(t *testing.T) {
			t.Parallel()

			actual, err := svcwifi.New(testCase.provider).GetNames()
			if testCase.errContains != "" {
				require.ErrorContains(t, err, testCase.errContains)
				require.ErrorIs(t, err, errDriverFailure)
				require.Nil(t, actual)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expected, actual)
		})
	}
}
