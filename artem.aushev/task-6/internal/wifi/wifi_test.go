package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	internalwifi "artem.aushev/task-6/internal/wifi"
)

var (
	errDriverFailure    = errors.New("wifi driver error")
	errInvalidSliceType = errors.New("unexpected interfaces type")
)

type stubWiFiHandle struct {
	mock.Mock
}

func (sh *stubWiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	retArgs := sh.Called()

	var devices []*wifi.Interface

	rawVal := retArgs.Get(0)
	if rawVal != nil {
		casted, isValid := rawVal.([]*wifi.Interface)
		if !isValid {
			return nil, fmt.Errorf("%w: %T", errInvalidSliceType, rawVal)
		}

		devices = casted
	}

	err := retArgs.Error(1)
	if err != nil {
		return devices, fmt.Errorf("wifi mock interfaces: %w", err)
	}

	return devices, nil
}

func parseHardwareAddr(t *testing.T, rawMAC string) net.HardwareAddr {
	t.Helper()

	hwAddr, err := net.ParseMAC(rawMAC)
	require.NoError(t, err)

	return hwAddr
}

func checkWiFiOutcome[T any](
	t *testing.T,
	handleMock *stubWiFiHandle,
	actual T,
	err error,
	expected T,
	expectedErr error,
	errSubstring string,
) {
	t.Helper()

	if expectedErr != nil || errSubstring != "" {
		require.Error(t, err)

		if errSubstring != "" {
			require.ErrorContains(t, err, errSubstring)
		}

		if expectedErr != nil {
			require.ErrorIs(t, err, expectedErr)
		}

		var emptyVal T

		require.Equal(t, emptyVal, actual)

		handleMock.AssertExpectations(t)

		return
	}

	require.NoError(t, err)
	require.Equal(t, expected, actual)

	handleMock.AssertExpectations(t)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	firstMAC := parseHardwareAddr(t, "11:22:33:44:55:66")
	secondMAC := parseHardwareAddr(t, "aa:bb:cc:dd:ee:ff")

	cases := []struct {
		title        string
		prepareMock  func(handleMock *stubWiFiHandle)
		expected     []net.HardwareAddr
		expectedErr  error
		errSubstring string
	}{
		{
			title: "success",
			prepareMock: func(handleMock *stubWiFiHandle) {
				devices := []*wifi.Interface{
					{
						Index:        0,
						Name:         "wlan0",
						HardwareAddr: firstMAC,
						PHY:          0,
						Device:       0,
						Type:         wifi.InterfaceTypeUnspecified,
						Frequency:    0,
					},
					{
						Index:        0,
						Name:         "wlan1",
						HardwareAddr: secondMAC,
						PHY:          0,
						Device:       0,
						Type:         wifi.InterfaceTypeUnspecified,
						Frequency:    0,
					},
				}

				handleMock.On("Interfaces").Return(devices, nil).Once()
			},
			expected:     []net.HardwareAddr{firstMAC, secondMAC},
			expectedErr:  nil,
			errSubstring: "",
		},
		{
			title: "empty",
			prepareMock: func(handleMock *stubWiFiHandle) {
				var devices []*wifi.Interface

				handleMock.On("Interfaces").Return(devices, nil).Once()
			},
			expected:     []net.HardwareAddr{},
			expectedErr:  nil,
			errSubstring: "",
		},
		{
			title: "error",
			prepareMock: func(handleMock *stubWiFiHandle) {
				var devices []*wifi.Interface

				handleMock.On("Interfaces").Return(devices, errDriverFailure).Once()
			},
			expected:     nil,
			expectedErr:  errDriverFailure,
			errSubstring: "getting interfaces",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.title, func(t *testing.T) {
			t.Parallel()

			handleMock := &stubWiFiHandle{
				Mock: mock.Mock{},
			}
			testCase.prepareMock(handleMock)

			actual, err := internalwifi.New(handleMock).GetAddresses()

			checkWiFiOutcome(t, handleMock, actual, err, testCase.expected, testCase.expectedErr, testCase.errSubstring)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		title        string
		prepareMock  func(handleMock *stubWiFiHandle)
		expected     []string
		expectedErr  error
		errSubstring string
	}{
		{
			title: "success",
			prepareMock: func(handleMock *stubWiFiHandle) {
				devices := []*wifi.Interface{
					{
						Index:        0,
						Name:         "wlan0",
						HardwareAddr: nil,
						PHY:          0,
						Device:       0,
						Type:         wifi.InterfaceTypeUnspecified,
						Frequency:    0,
					},
					{
						Index:        0,
						Name:         "wlan1",
						HardwareAddr: nil,
						PHY:          0,
						Device:       0,
						Type:         wifi.InterfaceTypeUnspecified,
						Frequency:    0,
					},
				}

				handleMock.On("Interfaces").Return(devices, nil).Once()
			},
			expected:     []string{"wlan0", "wlan1"},
			expectedErr:  nil,
			errSubstring: "",
		},
		{
			title: "empty",
			prepareMock: func(handleMock *stubWiFiHandle) {
				var devices []*wifi.Interface

				handleMock.On("Interfaces").Return(devices, nil).Once()
			},
			expected:     []string{},
			expectedErr:  nil,
			errSubstring: "",
		},
		{
			title: "error",
			prepareMock: func(handleMock *stubWiFiHandle) {
				var devices []*wifi.Interface

				handleMock.On("Interfaces").Return(devices, errDriverFailure).Once()
			},
			expected:     nil,
			expectedErr:  errDriverFailure,
			errSubstring: "getting interfaces",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.title, func(t *testing.T) {
			t.Parallel()

			handleMock := &stubWiFiHandle{
				Mock: mock.Mock{},
			}
			testCase.prepareMock(handleMock)

			actual, err := internalwifi.New(handleMock).GetNames()

			checkWiFiOutcome(t, handleMock, actual, err, testCase.expected, testCase.expectedErr, testCase.errSubstring)
		})
	}
}
