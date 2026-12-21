package day04

import (
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(bardcodes []Barcode) int {
	result := 0

	for _, barcode := range bardcodes {
		result += barcode.Decode()
	}

	return result
}

// ========================
// II
// ========================

func II(bardcodes []Barcode) int {
	var merged strings.Builder

	for _, barcode := range bardcodes {
		merged.WriteString(string(barcode))
	}

	barcode := Barcode(merged.String())
	return barcode.Decode()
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

step:
	for i := 1; i <= len(b); i++ { // Window Size
		want := make([]byte, i)

		for j := 0; j < len(b); j++ {
			c := b[j]
			if c == '?' {
				continue
			}

			r := j % i
			if want[r] == 0 {
				want[r] = c
			} else if want[r] != c {
				continue step
			}
		}

		return i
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
