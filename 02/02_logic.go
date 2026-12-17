package day02

import (
	"cmp"
	"maps"
	"slices"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// GLOBAL
// ========================

var PATTERN = "roygbv"
var LENGTH = len(PATTERN)
var ORDER = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

func getDistance(current, next int) int {
	if current < next {
		return next - current
	}
	return LENGTH - (current - next)

}

// ========================
// I
// ========================
func I(sequence Sequence) int {
	index := 0
	steps := 0

	for _, char := range sequence {
		current := rune(PATTERN[index])
		nextIndex := ORDER[char]

		if char == current {
			steps += LENGTH
		} else {
			steps += getDistance(index, nextIndex)
			index = nextIndex
		}
	}

	return steps
}

// ========================
// II
// ========================
func II(sequence Sequence) int {
	count := make(map[rune]int)
	for _, char := range sequence {
		count[char]++
	}

	totalDistance := count['r'] * LENGTH
	index := ORDER['r']
	delete(count, 'r')

	for len(count) > 0 {
		keys := slices.Collect(maps.Keys(count))
		slices.SortFunc(keys, func(a, b rune) int {
			return cmp.Compare(getDistance(index, ORDER[b]), getDistance(index, ORDER[a]))
		})
		next := keys[0]
		totalDistance += (count[next]-1)*LENGTH + getDistance(index, ORDER[next])
		index = ORDER[next]
		delete(count, next)
	}

	return totalDistance
}

// ========================
// PARSER
// ========================

type Sequence []rune

func parseInput(file string) Sequence {
	data := utils.ReadFile(file)
	return []rune(data)
}
