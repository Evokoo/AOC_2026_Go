package day03

func Solve(file string, part int) int {
	grid := parseInput(file)

	switch part {
	case 1:
		return I(grid)
	case 2:
		return 0
	}

	panic("Invalid part")
}
