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

	// log.Println("input is", input)

	counter := -1

	if string(b[0]) == string(input[0]) {
		counter = counter + 6
	}

	for idx, v := range input {
		counter++
		if string(b[0]) == string(v) {
			if len(b) == 1 {
				break
			}
			// log.Println("match, reset counter to 1, input", string(v))
			input = input[idx:] + strings.Repeat(baseInput, idx)
			// log.Println("input left ->", string(input))
			b = b[1:]
			// log.Println("program left ->", string(b))

			// log.Println("counter", counter)
			// log.Println("===============")
		}

	}

	log.Println(counter)

}
