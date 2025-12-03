package main

import (
	"fmt"
	"strconv"
)

func day3() {
	maxBatteries := 12
	banks := LoadInput(3)	

	sum := 0
	for _, bank := range banks {
		curNumStr := ""
		bankLen := len(bank)

		lastNumIndex := 0
		for i := range maxBatteries {
			maxNum := 0
			end := bankLen - (maxBatteries - 1 - i)
			for j := lastNumIndex; j < end; j++ {
				numStr := string(bank[j])
				num, _ := strconv.Atoi(numStr)

				if num > maxNum {
					maxNum = num
					lastNumIndex = j + 1
				}
			}
			curNumStr += strconv.Itoa(maxNum)
		}

		fmt.Printf("%v\n", curNumStr)

		num, _ := strconv.Atoi(curNumStr)
		sum += num
	}
	fmt.Printf("Sum: %v\n", sum)
}
