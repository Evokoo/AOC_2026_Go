package day06

import (
	"strconv"
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(lights Lights) int {
	for len(lights) > 1 {
		var remove []*Light
		for _, l := range lights {
			if len(l.connections) == 2 || len(l.connections) == 3 {
				remove = append(remove, l)
			}
		}

		if len(remove) == 0 {
			break
		}

		for _, l := range remove {
			for neighbor := range l.connections {
				neighbor.connections.Remove(l)
			}
			delete(lights, l.id)
		}
	}

	for id := range lights {
		return id
	}

	panic("Center not found")
}

// ========================
// PARSER
// ========================

type Light struct {
	id          int
	connections utils.Set[*Light]
}

type Lights map[int]*Light

func (l Lights) newLight(id int) *Light {
	if existing, found := l[id]; found {
		return existing
	}
	l[id] = &Light{id: id, connections: make(utils.Set[*Light])}
	return l[id]
}

func parseInput(file string) Lights {
	data := utils.ReadFile(file)
	lights := make(Lights)

	for line := range strings.SplitSeq(data, "\n") {
		matches := utils.QuickMatch(line, `\d+`)

		var currentLights []*Light
		for _, match := range matches {
			id, _ := strconv.Atoi(match)
			light := lights.newLight(id)
			currentLights = append(currentLights, light)
		}

		for _, l := range currentLights[1:] {
			currentLights[0].connections.Add(l)
			l.connections.Add(currentLights[0])
		}
	}

	return lights
}
