package day08

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

func I() {}

// ========================
// PARSER
// ========================

type Password struct {
	seed          string
	start, length int
}

func parseInput(file string) {
	data := utils.ReadFile(file)

	var password Password

	for i, line := range strings.Split(data, "\n") {
		fields := strings.Fields(line)
		switch i {
		case 0:
			password.seed = fields[len(fields)-1]
		default:
			n, _ := strconv.Atoi(fields[len(fields)-1])
			if i == 1 {
				password.start = n
			} else {
				password.length = n
			}
		}
	}

	fmt.Println(password)
}
