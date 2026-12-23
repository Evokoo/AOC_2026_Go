package day10

func Solve(file string, part int) int {
	mazes := parseInput(file)

	switch part {
	case 1:
		return I(mazes)
	case 2:
		return 0
	}

	panic("Invalid part")
}
