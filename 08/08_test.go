package day08_test

import (
	"fmt"

	. "github.com/Evokoo/AOC_2026_Go/08"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type Test struct {
	file   string
	part   int
	target string
}

var tests = []Test{
	{part: 1, file: "inputs/example_I.txt", target: "dceacbed"},
	{part: 1, file: "inputs/input.txt", target: "pbbkcsppkvwspbtv"},
	// {part: 2, file: "inputs/example_II.txt", target: "____"},
	// {part: 2, file: "inputs/input.txt", target: "____"},
}

var _ = Describe("AOC_2026_Go - 08", func() {
	for _, test := range tests {
		msg := fmt.Sprintf("Testing Part %d with %s", test.part, test.file)
		It(msg, func() {
			result := Solve(test.file, test.part)
			Expect(result).To(Equal((test.target)))
		})
	}
})
