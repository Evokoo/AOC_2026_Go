package day02

import (
	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I && II
// ========================

var PATTERN = "roygbv"
var LENGTH = len(PATTERN)
var ORDER = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

func I(sequence Sequence) int {
	index := 0
	steps := 0

	for _, char := range sequence {
		current := rune(PATTERN[index])
		nextIndex := ORDER[char]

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

type Sequence []rune

func (s Sequence) ReOrder() Sequence {
	count := make(map[rune]int)
	for _, char := range s {
		count[char]++
	}

	var result Sequence

	for range count['r'] {
		result = append(result, 'r')
	}
	for range count['v'] {
		result = append(result, 'v')
	}
	for range count['o'] {
		result = append(result, 'o')
	}
	for range count['b'] {
		result = append(result, 'b')
	}
	for range count['y'] {
		result = append(result, 'y')
	}
	for range count['g'] {
		result = append(result, 'g')
	}

	return result
}

func parseInput(file string) Sequence {
	data := utils.ReadFile(file)
	return []rune(data)
}
