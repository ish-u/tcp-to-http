package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func getLinesChannel(conn net.Conn) <-chan string {
	lineChannel := make(chan string)
	line := ""

	go func() {

		defer close(lineChannel)
		defer conn.Close()

		b := make([]byte, 8, 8)
		for {
			n, err := conn.Read(b)
			if err != nil {
				if err == io.EOF {
					if len(line) > 0 {
						lineChannel <- line
					}
					break
				}
			}
			line += string(b[:n])
			parts := strings.Split(line, "\n")
			for i := range len(parts) - 1 {
				lineChannel <- parts[i]
			}
			line = parts[len(parts)-1]
		}

	}()

	return lineChannel
}

func main() {
	l, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal("Failed to open TCP connection", err)

	}
	defer l.Close()
	defer fmt.Println("Disconnected")

	for {
		conn, err := l.Accept()
		fmt.Println("Connected")
		if err != nil {
			log.Fatal("Failed to accept", err)

		}

		for line := range getLinesChannel(conn) {
			fmt.Printf("%s\n", line)
		}

	}

}
