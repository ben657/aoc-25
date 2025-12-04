package main

import "fmt"

func day4() {
	lines := LoadInput(4)
	w := len(lines[0])
	h := len(lines)
	grid := make([][]string, h)
	for i, line := range lines {
		grid[i] = make([]string, len(line))
		for j, char := range line {
			grid[i][j] = string(char)
		}
	}

	IsPosValid := func (x int, y int) bool {
		return x >= 0 && x < w && y >= 0 && y < h
	}

	RemoveRolls := func() int {
		rollsToRemove := make([]Pos, 0)
		for y := range h {
			for x:= range w {
				char := grid[y][x]
				if char != "@" {
					fmt.Printf(char)
					continue
				}
				surroundingRolls := 0
				for y2 := y - 1; y2 <= y + 1; y2++ {
					for x2 := x - 1; x2 <= x + 1; x2++ {
						if IsPosValid(x2, y2) && !(x == x2 && y == y2) && grid[y2][x2] == "@" {
							surroundingRolls += 1
						}
					}
				}
				if surroundingRolls < 4 {
					rollsToRemove = append(rollsToRemove, Pos{x,y})
					fmt.Printf("O")
				} else {
					fmt.Printf("@")
				}
			}
			fmt.Printf("\n")
		}
		fmt.Printf("\n")

		for _, pos := range rollsToRemove {
			grid[pos.Y][pos.X] = "x"
		}

		return len(rollsToRemove)
	}

	rollsRemoved := 0
	for removed := RemoveRolls(); removed != 0; removed = RemoveRolls() {
		rollsRemoved += removed
	}
	fmt.Printf("Rolls Removed: %v\n", rollsRemoved)
}
