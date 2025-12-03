package main

import (
	"fmt"
	"strconv"
	"strings"
)

func day2() {
	line := LoadInput(2)[0]

	ranges := strings.SplitSeq(line, ",")

	sum := 0

	for r := range ranges {
		parts := strings.Split(r, "-")
		from, _ := strconv.Atoi(parts[0])
		to, _ := strconv.Atoi(parts[1])

		for idNum := from; idNum <= to; idNum++ {
			idStr := strconv.Itoa(idNum)
			strLen := len(idStr)
			
			seqStr := ""
			seqLen := 0
			invalid := false
			for i, char := range idStr {
				if i > strLen / 2 {
					continue
				}

				seqStr += string(char)
				seqLen += 1
				count := strings.Count(idStr, seqStr)

				if count > 1 && count * seqLen == strLen {
					invalid = true
					fmt.Printf("%v\n", idStr)
					break
				}
			}

			if invalid {
				sum += idNum
			}
		}
	}

	fmt.Printf("\nSum: %v\n", sum)
}
