package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/kbnzhpp/task-6/internal/wifi"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errTest = errors.New("test error")

func testInterfaces() []*mdwifi.Interface {
	var (
		addr1 = net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
		addr2 = net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	)

	return []*mdwifi.Interface{
		{Name: "wlan0", HardwareAddr: addr1},
		{Name: "wlan1", HardwareAddr: addr2},
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	mock := wifi.NewMockWiFiHandle(t)

	assert.Equal(t, wifi.WiFiService{WiFi: mock}, wifi.New(mock))
}

func TestGetAddresses(t *testing.T) {
	var (
		addr1 = net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
		addr2 = net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	)

	t.Parallel()

	cases := []struct {
		name       string
		interfaces []*mdwifi.Interface
		err        error
		want       []net.HardwareAddr
	}{
		{name: "success", interfaces: testInterfaces(), want: []net.HardwareAddr{addr1, addr2}},
		{name: "one interface", interfaces: testInterfaces()[:1], want: []net.HardwareAddr{addr1}},
		{name: "no address", interfaces: []*mdwifi.Interface{{Name: "p2p0"}}, want: []net.HardwareAddr{nil}},
		{name: "empty list", interfaces: []*mdwifi.Interface{}, want: []net.HardwareAddr{}},
		{name: "nil list", want: []net.HardwareAddr{}},
		{name: "error", err: errTest},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mock := wifi.NewMockWiFiHandle(t)
			mock.EXPECT().Interfaces().Return(tc.interfaces, tc.err).Once()

			got, err := wifi.New(mock).GetAddresses()

			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				require.ErrorContains(t, err, "getting interfaces: ")
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestGetNames(t *testing.T) {
	var (
		addr1 = net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	)

	t.Parallel()

	cases := []struct {
		name       string
		interfaces []*mdwifi.Interface
		err        error
		want       []string
	}{
		{name: "success", interfaces: testInterfaces(), want: []string{"wlan0", "wlan1"}},
		{name: "one interface", interfaces: testInterfaces()[:1], want: []string{"wlan0"}},
		{name: "empty name", interfaces: []*mdwifi.Interface{{HardwareAddr: addr1}}, want: []string{""}},
		{name: "empty list", interfaces: []*mdwifi.Interface{}, want: []string{}},
		{name: "nil list", want: []string{}},
		{name: "error", err: errTest},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mock := wifi.NewMockWiFiHandle(t)
			mock.EXPECT().Interfaces().Return(tc.interfaces, tc.err).Once()

			got, err := wifi.New(mock).GetNames()

			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				require.ErrorContains(t, err, "getting interfaces: ")
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestErrorThenSuccess(t *testing.T) {
	t.Parallel()

	mock := wifi.NewMockWiFiHandle(t)
	mock.EXPECT().Interfaces().Return(nil, errTest).Once()
	mock.EXPECT().Interfaces().Return(testInterfaces(), nil).Once()

	service := wifi.New(mock)

	names, err := service.GetNames()
	require.ErrorIs(t, err, errTest)
	assert.Nil(t, names)

	names, err = service.GetNames()
	require.NoError(t, err)
	assert.Equal(t, []string{"wlan0", "wlan1"}, names)
}
