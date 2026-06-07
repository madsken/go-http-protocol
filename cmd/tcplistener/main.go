package main

import (
	"fmt"
	"log"
	"net"

	"github.com/madsken/http-protocol/internal/request"
)

const port = ":42069"

func main() {
	tcpListener, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("error creating tcp listener: %s\n", err)
	}
	defer tcpListener.Close()

	println("Listening")
	for {
		conn, err := tcpListener.Accept()
		if err != nil {
			log.Fatalf("could not create connection")
		}

		fmt.Println("connection established with", conn.RemoteAddr())

		req, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatalf("error parsing request input: %s", err)
		}
		fmt.Printf("Request line:\n - Method: %s\n - Target: %s\n - Version: %s\n", req.RequestLine.Method, req.RequestLine.RequestTarget, req.RequestLine.HTTPVersion)

		fmt.Println("TCP Connection closed")
	}
}
