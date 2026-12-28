package day09_test

import (
	"fmt"

	. "github.com/Evokoo/AOC_2026_Go/09"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type Test struct {
	file   string
	part   int
	target int
}

var tests = []Test{
	{part: 1, file: "inputs/example_I.txt", target: 1853455},
	// {part: 1, file: "inputs/input.txt", target: 7949369805},
	// {part: 2, file: "inputs/example_II.txt", target: -1},
	// {part: 2, file: "inputs/input.txt", target: -1},
}

var _ = Describe("AOC_2026_Go - 09", func() {
	for _, test := range tests {
		msg := fmt.Sprintf("Testing Part %d with %s", test.part, test.file)
		It(msg, func() {
			result := Solve(test.file, test.part)
			Expect(result).To(Equal((test.target)))
		})
	}
})
