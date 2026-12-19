/*
Copyright 2020 Kohl's Department Stores, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package main

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

const strHelloWorld = "Hello World!"

func TestHTTP(t *testing.T) {
	go func() {
		if err := httpHelloServer(8080); err != nil {
			t.Errorf("HTTP server failed: %v", err)
		}
	}()
	time.Sleep(time.Second)

	resp, err := http.Get("http://127.0.0.1:8080")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if http.StatusOK != resp.StatusCode {
		t.Fatalf("http test returned status: %d, wanted: %d", resp.StatusCode, http.StatusOK)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if strHelloWorld != string(body) {
		t.Errorf("returned body: %s, wanted: %s", string(body), strHelloWorld)
	}
}

func TestTCP(t *testing.T) {
	go func() {
		if err := tcpHelloServer(8081); err != nil {
			t.Errorf("TCP server failed: %v", err)
		}
	}()
	time.Sleep(time.Second)

	connection, err := net.Dial("tcp4", "127.0.0.1:8081")
	if err != nil {
		t.Fatal(err)
	}

	defer connection.Close()

	reply, _ := bufio.NewReader(connection).ReadString('\n')

	if strHelloWorld != reply {
		t.Errorf("returned body: %s, wanted: %s", reply, strHelloWorld)
	}
}

func TestHandleTCPConnection(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()

	go handleTCPConnection(serverConn)

	if err := clientConn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	reply, err := io.ReadAll(clientConn)
	if err != nil {
		t.Fatal(err)
	}
	if string(reply) != strHelloWorld {
		t.Errorf("returned body: %s, wanted: %s", string(reply), strHelloWorld)
	}
}

type stubConn struct {
	net.Conn
	deadlineErr error
	writeErr    error
	written     []byte
	closed      bool
}

func (c *stubConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{}
}

func (c *stubConn) Close() error {
	c.closed = true
	return nil
}

func (c *stubConn) SetWriteDeadline(time.Time) error {
	return c.deadlineErr
}

func (c *stubConn) Write(p []byte) (int, error) {
	if c.writeErr != nil {
		return 0, c.writeErr
	}
	c.written = append(c.written, p...)
	return len(p), nil
}

func TestHandleTCPConnectionDeadlineError(t *testing.T) {
	conn := &stubConn{deadlineErr: errors.New("deadline failed")}

	handleTCPConnection(conn)

	if len(conn.written) != 0 {
		t.Errorf("wrote %q after deadline error, wanted no write", string(conn.written))
	}
	if !conn.closed {
		t.Error("connection was not closed after deadline error")
	}
}

func TestHandleTCPConnectionWriteError(t *testing.T) {
	conn := &stubConn{writeErr: errors.New("write failed")}

	handleTCPConnection(conn)

	if !conn.closed {
		t.Error("connection was not closed after write error")
	}
}

func TestServeTCPReturnsNilWhenListenerClosed(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		done <- serveTCP(listener)
	}()

	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("serveTCP returned error after listener close: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("serveTCP did not return after listener close")
	}
}

func TestTCPHelloServerPortInUse(t *testing.T) {
	listener, err := net.Listen("tcp4", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port
	if err := tcpHelloServer(port); err == nil {
		t.Fatal("tcpHelloServer returned nil for a port in use, wanted error")
	}
}

func TestHTTPHelloServerInvalidPort(t *testing.T) {
	if err := httpHelloServer(-1); err == nil {
		t.Fatal("httpHelloServer returned nil for invalid port, wanted error")
	}
}
