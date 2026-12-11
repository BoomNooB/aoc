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

// 6+5+4+5+6+6

// obbvb
func main() {
	rawProg, err := os.ReadFile("program.txt")
	if err != nil {
		// log.Panic("something went wrong here")
	}

	progMap := map[string]int{}

	for _, v := range rawProg {
		_, ok := progMap[string(v)]
		if ok {
			progMap[string(v)]++
			continue
		}
		progMap[string(v)] = 1
	}

	log.Println(progMap)
	b := strings.Repeat("r", progMap["r"])

	for idx := len(baseInput) - 1; idx > 0; idx-- {
		v := string(baseInput[idx])
		b += strings.Repeat(v, progMap[v])
	}
	log.Println(b)

	input := strings.Repeat(baseInput, len(b))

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
