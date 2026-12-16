package day02

import (
	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

var PATTERN = "roygbv"
var LENGTH = len(PATTERN)

func I(sequence []rune) int {
	order := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	index := 0
	steps := 0

	for _, char := range sequence {
		current := rune(PATTERN[index])
		nextIndex := order[char]

		if char == current {
			steps += LENGTH
		} else if index < nextIndex {
			steps += nextIndex - index
			index = nextIndex
		} else if index > nextIndex {
			steps += LENGTH - (index - nextIndex)
			index = nextIndex
		}
	}

	return steps
}

// ========================
// PARSER
// ========================

func parseInput(file string) []rune {
	data := utils.ReadFile(file)
	return []rune(data)
}
