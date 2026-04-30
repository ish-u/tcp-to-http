package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	f, err := os.Open("./message.txt")
	if err != nil {
		log.Fatal("Failed to read file!")
	}

	b := make([]byte, 8)
	line := ""
	for {
		_, err := f.Read(b)
		if err != nil {
			if err == io.EOF {
				fmt.Printf("read: %s\n", line)
				if err := f.Close(); err != nil {
					log.Fatal(err)
				}
				return
			}
		}
		line += string(b)
		if len(strings.Split(line, "\n")) > 1 {
			fmt.Printf("read: %s\n", strings.Split(line, "\n")[0])
			line = strings.Split(line, "\n")[1]
		}
	}

}
