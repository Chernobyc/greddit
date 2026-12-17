package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestServerLimits(t *testing.T) {
	server := newServer("127.0.0.1:0", http.NotFoundHandler())
	if server.ReadHeaderTimeout != 5*time.Second || server.ReadTimeout != 15*time.Second ||
		server.WriteTimeout != 20*time.Second || server.IdleTimeout != time.Minute ||
		server.MaxHeaderBytes != 32*1024 {
		t.Fatal("unexpected server deadlines or header limit")
	}
	pool, err := poolConfig("postgres://localhost/example?pool_max_conns=20")
	if err != nil || pool.MaxConns != 12 {
		t.Fatalf("unexpected pool configuration: %v", err)
	}

	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	server.ReadHeaderTimeout = 100 * time.Millisecond
	go func() { _ = server.Serve(listener) }()
	conn, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: localhost\r\nX-Long: %s\r\n\r\n", strings.Repeat("a", 48*1024)); err != nil {
		t.Fatal(err)
	}
	response, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusRequestHeaderFieldsTooLarge {
		t.Fatalf("header overflow returned %d", response.StatusCode)
	}

	slow, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = slow.Close() }()
	if err := slow.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprint(slow, "GET / HTTP/1.1\r\nHost:"); err != nil {
		t.Fatal(err)
	}
	_, err = http.ReadResponse(bufio.NewReader(slow), nil)
	if err == nil {
		t.Fatal("server accepted incomplete headers")
	}
	if timeout, ok := err.(net.Error); ok && timeout.Timeout() {
		t.Fatal("client timed out before the server closed the connection")
	}
}
