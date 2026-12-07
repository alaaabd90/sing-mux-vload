package mux

import (
	"context"
	"github.com/hashicorp/yamux"
	M "github.com/sagernet/sing/common/metadata"
	"net"
	"testing"
	"time"
)

type lazyTestDialer struct{ conn net.Conn }

func (d lazyTestDialer) DialContext(context.Context, string, M.Socksaddr) (net.Conn, error) {
	return d.conn, nil
}
func (d lazyTestDialer) ListenPacket(context.Context, M.Socksaddr) (net.PacketConn, error) {
	panic("unused")
}

func TestVloadCanceledLazyHandshakeDoesNotLeak(t *testing.T) {
	a, b := net.Pipe()
	defer b.Close()
	ctx, cancel := context.WithCancel(context.Background())
	c := &Client{dialer: lazyTestDialer{a}, protocol: ProtocolYAMux}
	done := make(chan error, 1)
	go func() { _, err := c.dialSession(ctx); done <- err }()
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("canceled handshake succeeded")
		}
	case <-time.After(time.Second):
		t.Fatal("blocked handshake did not cancel")
	}
	if _, err := a.Write(nil); err == nil {
		t.Fatal("connection remains open")
	}
}

func TestVloadKeepalivePreservesWriteDeadline(t *testing.T) {
	config := yaMuxConfig()
	if config.KeepAliveInterval != 12*time.Second {
		t.Fatal(config.KeepAliveInterval)
	}
	if config.ConnectionWriteTimeout != yamux.DefaultConfig().ConnectionWriteTimeout {
		t.Fatal("write timeout changed")
	}
}
