package day01

func Solve(file string, part int) int {
	values := parseInput(file)

	switch part {
	case 1:
		return I(values, true)
	case 2:
		return I(values, false)
	}

	panic("Invalid part")
}
