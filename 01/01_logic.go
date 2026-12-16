package day01

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I && II
// ========================

func I(values []int, ascending bool) int {
	count := make(map[int]int)

	for _, value := range values {
		count[value]++
	}

	keys := make([]int, 0)
	for key := range count {
		keys = append(keys, key)
	}

	slices.SortFunc(keys, func(a, b int) int {
		if ascending {
			return cmp.Compare(count[b], count[a])
		} else {
			return cmp.Compare(count[a], count[b])
		}
	})

	result := 1
	for i := range 3 {
		result *= keys[i]
	}

	return result
}

// ========================
// PARSER
// ========================

func parseInput(file string) []int {
	data := utils.ReadFile(file)

	var values []int
	for value := range strings.SplitSeq(data, "\n") {
		n, _ := strconv.Atoi(value)
		values = append(values, n)
	}

	return values
}
