package day07

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(locations Locations, key string) string {
	target := locations[key]
	return fmt.Sprintf("%d,%d", target.x, target.y)
}

// ========================
// II
// ========================

func II(locations Locations) string {

	return fmt.Sprintf("%d,%d", 0, 0)
}

// ========================
// PARSER
// ========================

type Coordinate struct {
	x, y int
}
type Locations map[string]Coordinate

func parseInput(file string) Locations {
	data := utils.ReadFile(file)
	lines := strings.Split(data, "\n")

	locations := make(Locations)
	loopDetect := make(map[string]int)

	for len(lines) > 0 {
		line := lines[0]
		lines = lines[1:]

		if loopDetect[line] > 10 {
			continue
		} else {
			loopDetect[line]++
		}

		fields := strings.Fields(line)

		switch {
		case strings.Contains(line, "is at"):
			coord := strings.Split(fields[3], ",")
			x, _ := strconv.Atoi(coord[0])
			y, _ := strconv.Atoi(coord[1])
			locations[fields[0]] = Coordinate{x, y}
		case strings.Contains(line, "is between"):
			a, foundA := locations[fields[3]]
			b, foundB := locations[fields[5]]

			if foundA && foundB {
				x := a.x + (b.x-a.x)/2
				y := a.y + (b.y-a.y)/2
				locations[fields[0]] = Coordinate{x, y}
			} else {
				lines = append(lines, line)
			}
		case strings.Contains(line, "from"):
			if coord, found := locations[fields[4]]; found {
				offset := strings.Split(fields[2], ",")
				x, _ := strconv.Atoi(offset[0])
				y, _ := strconv.Atoi(offset[1])
				locations[fields[0]] = Coordinate{coord.x + x, coord.y + y}
			} else {
				lines = append(lines, line)
			}
		}
	}

	return locations
}
