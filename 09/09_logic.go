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
	circuit.Repair()
	circuit.View()
	return circuit.Quote()
}

// ========================
// PARSER
// ========================

type Coordinate struct{ x, y int }

var DIRECTIONS = []Coordinate{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

type Circuit struct {
	layout        [][]rune
	width, height int
}

func (c Circuit) Inspect(x, y int) (rune, bool) {
	var paths [4]int
	var tiles [4]rune

	for i, dir := range DIRECTIONS {
		nx := x + dir.x
		ny := y + dir.y

		if nx < 0 || nx >= c.width || ny < 0 || ny >= c.height {
			paths[i] = 1
		} else {
			tile := c.layout[ny][nx]
			tiles[i] = tile

			switch i {
			case 0: // Right
				if !strings.ContainsRune("-J7.", tile) {
					paths[i] = 1
				}
			case 1: // Left
				if !strings.ContainsRune("-FL.", tile) {
					paths[i] = 1
				}
			case 2: // Down
				if !strings.ContainsRune("|LJ.", tile) {
					paths[i] = 1
				}
			case 3: // Up
				if !strings.ContainsRune("|F7.", tile) {
					paths[i] = 1
				}
			}
		}
	}

	R, L, D, U := paths[0], paths[1], paths[2], paths[3]
	open := R + L + D + U

	if open == 2 {
		if R == 0 && D == 0 {
			return 'F', true
		}
		if L == 0 && D == 0 {
			return '7', true
		}
		if R == 0 && U == 0 {
			return 'L', true
		}
		if L == 0 && U == 0 {
			return 'J', true
		}
		if L == 0 && R == 0 {
			return '-', true
		}
		if U == 0 && D == 0 {
			return '|', true
		}
	} else {
		R, L, D, U := tiles[0], tiles[1], tiles[2], tiles[3]
		if strings.ContainsRune("-J7", R) && strings.ContainsRune("|JL", D) {
			return 'F', true
		}
		if strings.ContainsRune("-LF", L) && strings.ContainsRune("|JL", D) {
			return '7', true
		}
		if strings.ContainsRune("-J7", R) && strings.ContainsRune("|7F", U) {
			return 'L', true
		}
		if strings.ContainsRune("-LF", L) && strings.ContainsRune("|7F", U) {
			return 'J', true
		}
		if strings.ContainsRune("|F7", U) && strings.ContainsRune("|JL", D) {
			return '|', true
		}
		if strings.ContainsRune("-J7", R) && strings.ContainsRune("-FL", L) {
			return '-', true
		}
		if strings.ContainsRune("|F7", U) && strings.ContainsRune("|JL", D) {
			return '|', true
		}
	}

	return '.', false
}
func (c *Circuit) Repair() {
	updates := make(map[Coordinate]rune)
	for {
		clear(updates)
		for y, row := range c.layout {
			for x, r := range row {
				if r == '.' {
					if trace, valid := c.Inspect(x, y); valid {
						updates[Coordinate{x, y}] = trace
					}
				}
			}
		}

		if len(updates) == 0 {
			break
		}

		for coord, trace := range updates {
			c.layout[coord.y][coord.x] = trace
		}
	}
}
func (c Circuit) Quote() int {
	cost := 0

	for y, row := range c.layout {
		for x, char := range row {
			var base int
			switch char {
			case '|':
				base = 2
			case '-':
				base = 3
			case 'F':
				base = 5
			case '7':
				base = 7
			case 'L':
				base = 11
			case 'J':
				base = 13
			}

			cost += (y + 1 + 1000*x) * base
		}
	}

	return cost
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
