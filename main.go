package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	lineChannel := make(chan string)
	line := ""

	go func() {

		defer close(lineChannel)
		defer f.Close()

		b := make([]byte, 8, 8)
		for {
			n, err := f.Read(b)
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
	f, err := os.Open("./message.txt")
	if err != nil {
		log.Fatal("Failed to read file!")
	}

	for line := range getLinesChannel(f) {
		fmt.Printf("read: %s\n", line)
	}

}
