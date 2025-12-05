package main

import (
	"fmt"
	"bufio"
	"os"
)

func main() {
	// day1()
	// day2()
	// day3()
	// day4()
	day5()
}

func LoadInput(day int) []string {
	lines := make([]string, 0)

	file, _ := os.Open(fmt.Sprintf("./inputs/day%d.txt", day))
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines
}

type Pos struct {
	X, Y int
}
