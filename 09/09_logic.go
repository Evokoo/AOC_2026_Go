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

func (c Circuit) Inspect(x, y int) {
	//FUCK THIS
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
