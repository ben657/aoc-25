package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func day5() {
	lines := LoadInput(5)

	ranges := make([][2]int, 0)

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			break
		}

		parts := strings.Split(line, "-")
		from, _ := strconv.Atoi(parts[0])
		to, _ := strconv.Atoi(parts[1])
		ranges = append(ranges,[2]int{from, to})
	}

	slices.SortFunc(ranges, func(a, b [2]int) int { return a[0] - b[0] })

	RangeContains := func(r [2]int, v int) bool {
		return v >= r[0] && v <= r[1]
	}

	RangeOverlaps := func(a [2]int, b [2]int) bool {
		return RangeContains(a, b[0]) || RangeContains(a, b[1]) || RangeContains(b, a[0]) || RangeContains(b, a[1])
	}

	combinedRanges := append(make([][2]int, 0), ranges[0])

	for _, r := range ranges[1:] {
		overlappedRanges := make([]int, 0)
		for i, r2 := range combinedRanges {
			if RangeOverlaps(r, r2) {
				overlappedRanges = append(overlappedRanges, i)
			}
		}	

		if len(overlappedRanges) == 0 {
			combinedRanges = append(combinedRanges, r)
			continue
		}

		combinedRange := r
		for _, i := range overlappedRanges {
			if combinedRanges[i][0] < combinedRange[0] {
				combinedRange[0] = combinedRanges[i][0]
			}
			
			if combinedRanges[i][1] > combinedRange[1] {
				combinedRange[1] = combinedRanges[i][1]
			}
		}

		for i := len(overlappedRanges) - 1; i >= 0; i-- {
			j := overlappedRanges[i]
			combinedRanges = append(combinedRanges[:j], combinedRanges[j+1:]...)
		}
		combinedRanges = append(combinedRanges, combinedRange)
	}

	fmt.Printf("%v\n", ranges)
	fmt.Printf("%v\n", combinedRanges)

	freshIdCount := 0
	for _, r := range combinedRanges {
		freshIdCount += r[1] - r[0] + 1
	}

	fmt.Printf("Fresh Ids: %v\n", freshIdCount)
}
