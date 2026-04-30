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

		b := make([]byte, 8)
		for {
			_, err := f.Read(b)
			if err != nil {
				if err == io.EOF {
					lineChannel <- line
					break
				}
			}
			line += string(b)
			if len(strings.Split(line, "\n")) > 1 {
				lineChannel <- strings.Split(line, "\n")[0]
				line = strings.Split(line, "\n")[1]
			}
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
