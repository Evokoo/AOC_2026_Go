package day09

func Solve(file string, part int) int {
	circuit := parseInput(file)

	switch part {
	case 1:
		return I(circuit)
	case 2:
		return 0
	}

	panic("Invalid part")
}
