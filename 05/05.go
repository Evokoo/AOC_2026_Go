package day05

func Solve(file string, part int) int {
	buttons := parseInput(file)

	switch part {
	case 1:
		return I(buttons)
	case 2:
		return II(buttons)
	}

	panic("Invalid part")
}
