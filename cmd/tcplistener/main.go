package main

import (
	"asdf/tcp_to_http/internal/request"
	"fmt"
	"log"
	"net"
)

func main() {
	l, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("Failed to open TCP connection", err)

	}
	defer l.Close()

	for {
		conn, err := l.Accept()
		fmt.Println("Connected")
		if err != nil {
			log.Fatal("Failed to accept", err)

		}

		r, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatal("Failed to handle request", err)

		}
		fmt.Printf("Request line:\n")
		fmt.Printf("- Method: %s\n", r.RequestLine.Method)
		fmt.Printf("- Target: %s\n", r.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", r.RequestLine.HttpVersion)

		fmt.Println("Disconnected")

	}

}
