package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		log.Fatal("Failed to open resolve UDP address", err)

	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		log.Fatal("Failed to dial UDP address", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(">")
		str, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal("Failed to read string", err)
		}
		fmt.Printf("%s", str)

		_, err = conn.Write([]byte(str))
		if err != nil {
			log.Fatal("Failed to dial UDP address", err)
		}
	}

}
