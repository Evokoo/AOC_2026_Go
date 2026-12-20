package day06

func Solve(file string, part int) int {
	lights := parseInput(file)

	switch part {
	case 1:
		return I(lights)
	case 2:
		return 0
	}

	panic("Invalid part")
}
