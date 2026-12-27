package day09

import (
	"fmt"
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================

// I

// ========================

func I(circuit Circuit) int {

	updates := make(map[Coordinate]rune)

	for round := 0; ; round++ {
		clear(updates)

		fmt.Println(round)
		for y, row := range circuit.layout {
			for x, r := range row {
				if r == '.' {
					if trace := circuit.Inspect(x, y); trace != '.' {
						updates[Coordinate{x, y}] = trace
					}
				}
			}
		}

		if len(updates) == 0 {
			break
		}

		for coord, trace := range updates {
			circuit.Update(coord.x, coord.y, trace)
		}
	}

	fmt.Println()
	circuit.View()

	return 0

}

// ========================
// PARSER
// ========================

type Coordinate struct{ x, y int }

var DIRECTIONS = []Coordinate{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

type Circuit struct {
	layout        [][]rune
	width, height int
}

// R D L U
var TRACEMAP = map[string]rune{
	"..##": 'F',
	"..#D": 'F',
	"..#":  '7',
	".D#.": 'L',
	".##.": 'L',
	"DD..": 'J',
	"##..": 'J',
	"D.D.": '-',
	"D.D#": '-',
	"U#U.": '-',
}

var TRACE_ENCODE = map[rune]rune{
	'F': 'D', '7': 'D', 'J': 'U', 'L': 'U', '#': '#', '-': 'H', '|': 'V', '.': '.',
}

func (c Circuit) Inspect(x, y int) rune {
	neighbours := make([]rune, 4)

	for i, dir := range DIRECTIONS {
		next := Coordinate{x + dir.x, y + dir.y}

		if next.x >= 0 && next.x < c.width && next.y >= 0 && next.y < c.height {
			neighbours[i] = TRACE_ENCODE[c.layout[next.y][next.x]]

		} else {
			neighbours[i] = '#'
		}
	}

	fmt.Println(x, y, string(neighbours))

	if trace, found := TRACEMAP[string(neighbours)]; found {
		return trace
	} else {
		return '.'
	}
}
func (c *Circuit) Update(x, y int, trace rune) {
	c.layout[y][x] = trace
}
func (c Circuit) View() {
	for _, row := range c.layout {
		fmt.Println(string(row))
	}
}

func parseInput(file string) Circuit {
	data := utils.ReadFile(file)
	circuit := Circuit{make([][]rune, 0), 0, 0}

	for line := range strings.SplitSeq(data, "\n") {
		if circuit.width == 0 {
			circuit.width = len(line)
		}
		circuit.layout = append(circuit.layout, []rune(line))
		circuit.height++
	}

	return circuit
}
