package day11

func Solve(file string, part int) int {
	instructions := parseInput(file)

	switch part {
	case 1:
		return I(instructions)
	case 2:
		return 0
	}

	panic("Invalid part")
}
