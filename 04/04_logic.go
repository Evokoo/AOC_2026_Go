package day04

import (
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(bardcodes []Barcode) int {

	for _, barcode := range bardcodes {
		barcode.Decode()
	}
	return 0
}

// ========================
// PARSER
// ========================

type Barcode string

func (b Barcode) Decode() int {
	count := make(map[rune]int)
	for _, char := range b {
		count[char]++
	}

	if count['?'] == len(b) || len(count) == 2 && count['?'] > 0 {
		return 1
	}

	return 0
}

func parseInput(file string) []Barcode {
	data := utils.ReadFile(file)

	var barcodes []Barcode
	for line := range strings.SplitSeq(data, "\n") {
		barcodes = append(barcodes, Barcode(line))
	}

	return barcodes
}
