package day05

import (
	"strconv"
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

type Microwave struct {
	display int
}

func (m *Microwave) Append(n int) {
	m.display = m.display*10 + n
}
func (m *Microwave) Multiply(n int) {
	m.display *= n
}
func (m *Microwave) Divide(n int) {
	m.display /= n
}
func (m *Microwave) Replace(a, b int) {
	s := strconv.Itoa(m.display)
	digits := []rune(s)

	from := rune(a + '0')
	to := rune(b + '0')

	for i, digit := range digits {
		if digit == from {
			digits[i] = to
		}
	}
	result, _ := strconv.Atoi(string(digits))
	m.display = result
}
func (m *Microwave) Oct() {
	octStr := strconv.FormatInt(int64(m.display), 8)
	oct, _ := strconv.Atoi(octStr)
	m.display = oct
}
func (m *Microwave) Delete() {
	if m.display < 10 {
		m.display = 0
	} else {
		digit := m.display % 10
		m.display -= digit
		m.display /= 10
	}
}

func parseInput(file string) []string {
	data := utils.ReadFile(file)
	return strings.Fields(data)
}
