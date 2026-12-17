package day03

import (
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(grid Grid) int {
	boxes := 0

	for point := range grid.points {
		a := Coordinate{point.x + 1, point.y}
		b := Coordinate{point.x, point.y + 1}
		c := Coordinate{point.x + 1, point.y + 1}

		for grid.InBounds(a) && grid.InBounds(b) && grid.InBounds(c) {
			if grid.points.Has(a) && grid.points.Has(b) && grid.points.Has(c) {
				boxes++
			}
			a.x++
			b.y++
			c.x++
			c.y++
		}
	}

	return boxes
}

// ========================
// II
// ========================

func II(grid Grid, run, rise int) int {
	boxes := 0

	ux, uy := run, rise
	vx, vy := -rise, run
	dx, dy := ux+vx, uy+vy

	for point := range grid.points {
		a := Coordinate{point.x + ux, point.y + uy}
		b := Coordinate{point.x + vx, point.y + vy}
		c := Coordinate{point.x + dx, point.y + dy}

		if grid.InBounds(a) && grid.InBounds(b) && grid.InBounds(c) &&
			grid.points.Has(a) && grid.points.Has(b) && grid.points.Has(c) {
			boxes++
		}
	}

	return boxes
}

// ========================
// PARSER
// ========================

type Coordinate struct {
	x, y int
}
type Grid struct {
	points     utils.Set[Coordinate]
	rows, cols int
}

func (g Grid) InBounds(point Coordinate) bool {
	if point.x < 0 || point.x >= g.cols || point.y < 0 || point.y >= g.rows {
		return false
	}
	return true
}

func parseInput(file string) Grid {
	data := utils.ReadFile(file)
	grid := Grid{make(utils.Set[Coordinate]), 0, 0}

	for y, row := range strings.Split(data, "\n") {
		if grid.cols == 0 {
			grid.cols = len(row)
		}

		for x, char := range row {
			if char == '#' {
				grid.points.Add(Coordinate{x, y})
			}
		}

		grid.rows++
	}

	return grid
}
