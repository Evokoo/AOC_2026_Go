package day04

func Solve(file string, part int) int {
	barcodes := parseInput(file)

	switch part {
	case 1:
		return I(barcodes)
	case 2:
		return 0
	}

	panic("Invalid part")
}
