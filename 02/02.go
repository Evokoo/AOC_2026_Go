package day02

func Solve(file string, part int) int {
	sequence := parseInput(file)

	switch part {
	case 1:
		return I(sequence)
	case 2:
		reOrdered := sequence.ReOrder()
		return I(reOrdered)
	}

	panic("Invalid part")
}
