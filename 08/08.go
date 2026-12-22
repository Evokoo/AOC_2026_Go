package day08

func Solve(file string, part int) string {
	spec := parseInput(file)

	switch part {
	case 1:
		return I(spec)
	case 2:
		return "ANSWER"
	}

	panic("Invalid part")
}
