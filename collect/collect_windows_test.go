package collect

import (
	"net"
	"os"
	"strings"
	"testing"
)

// Takes a real snapshot: our own process, our own listener and our own loopback connection must be in it.
func TestTakeSeesOwnSockets(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		if c, err := ln.Accept(); err == nil {
			defer c.Close()
			select {}
		}
	}()
	cl, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer cl.Close()

	s, err := New().Take()
	if err != nil {
		t.Fatal(err)
	}
	me := uint32(os.Getpid())
	p, ok := s.Procs[me]
	if !ok || !strings.HasSuffix(strings.ToLower(p.Exe), ".exe") {
		t.Fatalf("own process missing or no path: %+v", p)
	}
	var listen, conn bool
	for _, sk := range s.Sockets {
		if sk.PID != me {
			continue
		}
		if sk.Listen && sk.Local == ln.Addr().String() {
			listen = true
		}
		if !sk.Listen && sk.Remote == ln.Addr().String() && sk.Local == cl.LocalAddr().String() {
			conn = true
		}
	}
	if !listen || !conn {
		t.Fatalf("listen=%v conn=%v; own sockets not found among %d", listen, conn, len(s.Sockets))
	}
}
