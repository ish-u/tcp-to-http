package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	f, err := os.Open("./message.txt")
	if err != nil {
		log.Fatal("Failed to read file!")
	}

	b := make([]byte, 8)
	for {

		_, err := f.Read(b)
		if err != nil {
			if err == io.EOF {
				if err := f.Close(); err != nil {
					log.Fatal(err)
				}
				return
			}
		}
		fmt.Printf("read: %s\n", b)
	}

}
