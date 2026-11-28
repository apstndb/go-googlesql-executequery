package webui

import (
	"net"
	"testing"
)

func TestServerListensOnIPv4Loopback(t *testing.T) {
	t.Parallel()

	listener, err := NewServer(0).listen()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := listener.Close(); err != nil {
			t.Error(err)
		}
	})

	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok || !addr.IP.Equal(net.IPv4(127, 0, 0, 1)) || addr.Port == 0 {
		t.Fatalf("listener address = %v, want 127.0.0.1 with an assigned port", listener.Addr())
	}
}
