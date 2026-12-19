package day05_test

import (
	"fmt"

	. "github.com/Evokoo/AOC_2026_Go/05"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type Test struct {
	file   string
	part   int
	target int
}

var tests = []Test{
	{part: 1, file: "inputs/example_I.txt", target: 4268},
	{part: 1, file: "inputs/input.txt", target: 18787},
	{part: 2, file: "inputs/example_II.txt", target: 35332647},
	{part: 2, file: "inputs/input.txt", target: 41068008},
}

var _ = Describe("AOC_2026_Go - 05", func() {
	for _, test := range tests {
		msg := fmt.Sprintf("Testing Part %d with %s", test.part, test.file)
		It(msg, func() {
			result := Solve(test.file, test.part)
			Expect(result).To(Equal((test.target)))
		})
	}
})
