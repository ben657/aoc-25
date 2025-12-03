package main

import (
	"fmt"
	"strconv"
)

func day1() {
	fmt.Println("AOC 1")

	lines := LoadInput(1)

	value := 50
	zeroes := 0

	for _, line := range lines {
		dir := line[0:1]
		change, _ := strconv.Atoi(line[1:])
		fullTurns := change / 100
		change = change % 100

		newValue := value
		if dir == "L" {
			newValue -= change
		}
		if dir == "R" {
			newValue += change
		}

		if newValue > 99 {
			newValue = newValue - 100
			if newValue > 0 {
				zeroes += 1
			}
		}

		if newValue < 0 {
			newValue = newValue + 100
			if value != 0 {
				zeroes += 1
			}
		}

		if newValue == 0 {
			zeroes += 1
		}

		zeroes += fullTurns

		value = newValue

		fmt.Printf("%v\t Change: %v\t Turns: %v\t Value: %v\t Zeroes: %v\n", line, change, fullTurns, value, zeroes)
	}

	fmt.Println("Zeroes: " + strconv.Itoa(zeroes))
}
