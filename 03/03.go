package day03

func Solve(file string, part int) int {
	grid := parseInput(file)

	switch part {
	case 1:
		return I(grid)
	case 2:
		total := 0

		for run := 1; run < grid.cols; run++ {
			for rise := 0; rise < grid.rows; rise++ {
				total += II(grid, run, rise)
			}
		}
		return total
	}

	panic("Invalid part")
}
