package day11

import (
	"strconv"
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(instructions []Instruction) int {
	program := Program{2026}

	for _, instruction := range instructions {
		program.Run(instruction)
	}

	return program.register
}

// ========================
// PARSER
// ========================

type Instruction struct {
	check  func(acc int) bool
	action func(acc int) int
}

type Program struct {
	register int
}

func (p *Program) Run(instruction Instruction) {
	if instruction.check(p.register) {
		p.register = instruction.action(p.register)
	}
}

func parseInput(file string) []Instruction {
	data := utils.ReadFile(file)

	var instructions []Instruction
	for line := range strings.SplitSeq(data, "\n") {
		var instruction Instruction

		fields := strings.Fields(line)

		if strings.Contains(line, "if") {
			value, _ := strconv.Atoi(fields[8])

			if fields[7] == "<" {
				instruction.check = func(acc int) bool { return acc < value }
			} else {
				instruction.check = func(acc int) bool { return acc > value }
			}
		} else {
			instruction.check = func(acc int) bool { return true }
		}

		if value, err := strconv.Atoi(fields[2]); err == nil {
			if fields[3] == "-" {
				instruction.action = func(acc int) int { return value - acc }
			} else {
				instruction.action = func(acc int) int { return value + acc }
			}
		} else {
			value, _ := strconv.Atoi(fields[4])
			if fields[3] == "-" {
				instruction.action = func(acc int) int { return acc - value }
			} else {
				instruction.action = func(acc int) int { return acc + value }
			}
		}
		instructions = append(instructions, instruction)
	}

	return instructions
}
