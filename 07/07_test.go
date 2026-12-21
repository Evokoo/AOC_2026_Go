package day07_test

import (
	"fmt"

	. "github.com/Evokoo/AOC_2026_Go/07"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type Test struct {
	file   string
	part   int
	target string
}

var tests = []Test{
	{part: 1, file: "inputs/example_I.txt", target: "10185,13797"},
	{part: 1, file: "inputs/input.txt", target: "15589,12211"},
	// {part: 2, file: "inputs/example_II.txt", target: ""},
	{part: 2, file: "inputs/input.txt", target: "ANSWER"},
}

var _ = Describe("AOC_2026_Go - 07", func() {
	for _, test := range tests {
		msg := fmt.Sprintf("Testing Part %d with %s", test.part, test.file)
		It(msg, func() {
			result := Solve(test.file, test.part)
			Expect(result).To(Equal((test.target)))
		})
	}
})
