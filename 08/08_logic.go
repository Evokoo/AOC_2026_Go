package day08

import (
	"strconv"
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(spec Spec) string {

	result := []byte(spec.seed)

	for i := 0; len(result) < spec.start+spec.length; i++ {

		for j := i * 2; j >= i; j-- {
			result = append(result, result[j])
		}
	}

	return string(result)[spec.start : spec.start+spec.length]
}

// ========================
// PARSER
// ========================

type Spec struct {
	seed          string
	start, length int
}

func parseInput(file string) Spec {
	data := utils.ReadFile(file)

	var spec Spec

	for i, line := range strings.Split(data, "\n") {
		fields := strings.Fields(line)
		switch i {
		case 0:
			spec.seed = fields[len(fields)-1]
		default:
			n, _ := strconv.Atoi(fields[len(fields)-1])
			if i == 1 {
				spec.start = n - 1
			} else {
				spec.length = n
			}
		}
	}

	return spec
}
