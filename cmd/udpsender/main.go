package main

import (
	"bufio"
	"log"
	"net"
	"os"
)

func main() {
	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:42069")
	if err != nil {
		log.Fatalf("error resolving udp address: %s\n", err)
	}

	udpConn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		log.Fatalf("udp connection failed to establish %s\n", err)
	}
	defer udpConn.Close()

	reader := bufio.NewReader(os.Stdin)
	for {
		print(">")
		str, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalf("error reading input: %s\n", err)
		}
		_, err = udpConn.Write([]byte(str))
		if err != nil {
			log.Fatalf("could not write to udp connection: %s\n", err)
		}
	}
}
