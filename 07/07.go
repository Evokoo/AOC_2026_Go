package day07

func Solve(file string, part int) string {
	locations := parseInput(file)

	switch part {
	case 1:
		return I(locations, "SHOVEL")
	case 2:
		return II(locations)
	}

	panic("Invalid part")
}
