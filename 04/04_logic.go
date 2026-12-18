package day04

import (
	"fmt"
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

func I() {}

// ========================
// PARSER
// ========================

type Barcode struct {
	sequence string
}

func parseInput(file string) {
	data := utils.ReadFile(file)

	var barcodes []Barcode
	for line := range strings.SplitSeq(data, "\n") {
		barcodes = append(barcodes, Barcode{line})
	}

	fmt.Println(barcodes)

}
