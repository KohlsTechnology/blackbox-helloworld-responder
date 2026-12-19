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
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/KohlsTechnology/blackbox-helloworld-responder/pkg/version"
)

const tcpWriteTimeout = 5 * time.Second

func main() {
	log.SetOutput(os.Stdout)
	log.Println(versioninfo.Get())

	portHTTP := 8080
	portTCP := 8081
	var err error

	envPort, ok := os.LookupEnv("HELLO_WORLD_HTTP_PORT")
	if ok {
		portHTTP, err = strconv.Atoi(envPort)
		if err != nil {
			log.Fatal(err)
		}
	}
	envPort, ok = os.LookupEnv("HELLO_WORLD_TCP_PORT")
	if ok {
		portTCP, err = strconv.Atoi(envPort)
		if err != nil {
			log.Fatal(err)
		}
	}

	// Start the responders and surface startup errors from the main goroutine
	errCh := make(chan error, 2)
	go func() {
		errCh <- tcpHelloServer(portTCP)
	}()
	go func() {
		errCh <- httpHelloServer(portHTTP)
	}()

	if err := <-errCh; err != nil {
		log.Fatal(err)
	}
}

// httpHelloServer starts a simple HelloWorld Web Server
func httpHelloServer(port int) error {
	log.Printf("Starting 'Hello World!' HTTP Server on %d\n", port)
	mux := http.NewServeMux()
	httpsrv := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  10 * time.Second,
		Handler:      mux,
	}
	mux.HandleFunc("/", httpHelloHandler)
	if err := httpsrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// tcpHelloServer starts a simple HelloWorld TCP Server
func tcpHelloServer(port int) error {
	log.Printf("Starting 'Hello World!' TCP Server on %d\n", port)
	listener, err := net.Listen("tcp4", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}
	defer listener.Close()
	return serveTCP(listener)
}

// serveTCP accepts connections until the listener is closed
func serveTCP(listener net.Listener) error {
	for {
		connection, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		go handleTCPConnection(connection)
	}
}

// handleTCPConnection writes the greeting and closes the connection
func handleTCPConnection(connection net.Conn) {
	defer connection.Close()
	log.Printf("TCP %s\n", connection.RemoteAddr())
	if err := connection.SetWriteDeadline(time.Now().Add(tcpWriteTimeout)); err != nil {
		log.Println(err)
		return
	}
	if _, err := connection.Write([]byte(`Hello World!`)); err != nil {
		log.Println(err)
	}
}

// httpHelloServer responds with a simple static "Hello World!" text
func httpHelloHandler(res http.ResponseWriter, req *http.Request) {
	defer req.Body.Close()

	log.Printf("HTTP %s", req.RemoteAddr)
	header := res.Header()

	header.Set("Content-Type", "text/plain")
	header.Set("Cache-Control", "no-store")
	res.WriteHeader(http.StatusOK)

	fmt.Fprint(res, `Hello World!`)
}
