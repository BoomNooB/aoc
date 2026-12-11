package main

import (
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	rb, err := os.ReadFile("day1_input.txt")
	if err != nil {
		log.Println("something went wrong")
	}

	strRb := string(rb)

	nlb := strings.Split(strRb, "\n")

	countMap := map[string]int{}

	for _, val := range nlb {
		_, ok := countMap[val]
		if ok {
			counter := countMap[val]
			counter++
			countMap[val] = counter
		} else {
			countMap[val] = 1
		}
	}

	maxCnt := []int{0, 0, 0}
	maxVal := []string{"", "", ""}
	for numVal, numFound := range countMap {
		for idx, maxNumFound := range maxCnt {
			if numFound > maxNumFound {
				maxValClone := slices.Clone(maxVal)
				maxCntClone := slices.Clone(maxCnt)
				left := maxVal[:idx]
				right := maxValClone[idx:]

				maxVal = append(left, numVal)
				maxVal = append(maxVal, right...)
				maxVal = maxVal[:3]

				leftCount := maxCnt[:idx]
				rightCount := maxCntClone[idx:]
				maxCnt = append(leftCount, numFound)
				maxCnt = append(maxCnt, rightCount...)
				maxCnt = maxCnt[:3]

				break
			}
		}
	}

	finalResult := 1

	for _, strVal := range maxVal {
		numVal, err := strconv.Atoi(strVal)
		if err != nil {
			log.Println("something wrong")
		}

		finalResult *= numVal
	}

	log.Println("finalResultIs", finalResult)

}
