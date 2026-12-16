package day01

func Solve(file string, part int) int {
	values := parseInput(file)

	switch part {
	case 1:
		return I(values)
	case 2:
		return 0
	}

	panic("Invalid part")
}
