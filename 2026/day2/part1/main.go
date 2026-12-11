package main

import (
	// "log"
	"log"
	"os"
	"strings"
)

const (
	baseInput = "roygbv"
)

// obbvb
func main() {
	b, err := os.ReadFile("program.txt")
	if err != nil {
		// log.Panic("something went wrong here")
	}

	// log.Println("input ->", string(b), ", len ->", len(b))

	input := strings.Repeat(baseInput, len(b))

	// log.Println(input)

	counter := -1

	if string(b[0]) == string(input[0]) {
		counter = counter + 6
	}

	for idx := 0; idx < len(input); idx++ {
		counter++
		if string(b[0]) == string(input[idx]) {
			if len(b) == 1 {
				break
			}
			input = input[idx+1:]
			b = b[1:]
			idx = -1
		}

	}

	log.Println(counter)

}
