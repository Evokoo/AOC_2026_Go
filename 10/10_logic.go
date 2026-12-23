package day10

import (
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(mazes []Maze) int {
	total := 1

	for _, maze := range mazes {
		steps := maze.NavigateMaze()
		total *= steps
	}
	return total
}

// ========================
// PARSER
// ========================

var DIRECTIONS = []Coordinate{
	{0, 1}, {1, 0}, {-1, 0}, {0, -1},
}

type Coordinate struct {
	x, y int
}

type Maze struct {
	robots, shelters, walls utils.Set[Coordinate]
}

func newMaze() Maze {
	return Maze{
		robots:   make(utils.Set[Coordinate]),
		shelters: make(utils.Set[Coordinate]),
		walls:    make(utils.Set[Coordinate]),
	}
}

type State struct {
	pos   Coordinate
	steps int
}

func (m Maze) NavigateMaze() int {
	total := 0

	for robot := range m.robots {
		queue := []State{{robot, 0}}
		seen := make(utils.Set[Coordinate], 0)

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			if m.shelters.Has(current.pos) {
				total += current.steps
				break
			}

			if seen.Has(current.pos) {
				continue
			} else {
				seen.Add(current.pos)
			}

			for _, dir := range DIRECTIONS {
				next := Coordinate{current.pos.x + dir.x, current.pos.y + dir.y}

				if !m.walls.Has(next) {
					queue = append(queue, State{next, current.steps + 1})
				}
			}
		}
	}

	return total
}

func parseInput(file string) []Maze {
	data := utils.ReadFile(file)

	var mazes []Maze

	for section := range strings.SplitSeq(data, "\n\n") {
		maze := newMaze()

		for y, row := range strings.Split(section, "\n") {
			for x, col := range row {
				switch col {
				case '@':
					maze.robots.Add(Coordinate{x, y})
				case 'S':
					maze.shelters.Add(Coordinate{x, y})
				case '#':
					maze.walls.Add(Coordinate{x, y})
				}
			}
		}
		mazes = append(mazes, maze)
	}

	return mazes
}
