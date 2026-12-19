package day05

import (
	"strconv"
	"strings"

	"github.com/Evokoo/AOC_2026_Go/utils"
)

// ========================
// I
// ========================

func I(buttons []Buttons) int {
	values := make(utils.Set[int])
	BFS(buttons, values, 3)

	total := 0
	for value := range values {
		total += value
	}

	return total
}

func BFS(btns []Buttons, values utils.Set[int], limit int) {
	queue := []Microwave{{0, 0}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		values.Add(current.display)
		if current.inputs == limit {
			continue
		}

		for _, btn := range btns {
			nextDisplay := btn.action(current.display, btn.args...)
			if nextDisplay > 9999 {
				nextDisplay = current.display
			}
			queue = append(queue, Microwave{nextDisplay, current.inputs + 1})
		}
	}
}

// ========================
// PARSER
// ========================

type Microwave struct {
	display, inputs int
}

type Buttons struct {
	label  string
	args   []int
	action func(display int, args ...int) int
}

func Append(display int, args ...int) int {
	return display*10 + args[0]
}
func Multiply(display int, args ...int) int {
	return display * args[0]
}
func Divide(display int, args ...int) int {
	return display / args[0]
}
func Replace(display int, args ...int) int {
	s := strconv.Itoa(display)
	digits := []rune(s)

	from := rune(args[0] + '0')
	to := rune(args[1] + '0')

	for i, digit := range digits {
		if digit == from {
			digits[i] = to
		}
	}
	result, _ := strconv.Atoi(string(digits))
	return result
}
func Oct(display int, args ...int) int {
	octStr := strconv.FormatInt(int64(display), 8)
	oct, _ := strconv.Atoi(octStr)
	return oct
}
func Delete(display int, args ...int) int {
	n := display

	if n < 10 {
		n = 0
	} else {
		digit := n % 10
		n -= digit
		n /= 10
	}

	return n
}

func parseInput(file string) []Buttons {
	data := utils.ReadFile(file)

	var buttons []Buttons

	for _, button := range strings.Fields(data) {
		label := button[1 : len(button)-1]

		switch {
		case len(label) == 1:
			n, _ := strconv.Atoi(label)
			buttons = append(buttons, Buttons{button, []int{n}, Append})
		case label[0] == '*':
			n, _ := strconv.Atoi(string(label[1]))
			buttons = append(buttons, Buttons{button, []int{n}, Multiply})
		case label[0] == '/':
			n, _ := strconv.Atoi(string(label[1]))
			buttons = append(buttons, Buttons{button, []int{n}, Divide})
		case label[1] == '-' && label[2] == '>':
			a, _ := strconv.Atoi(string(label[0]))
			b, _ := strconv.Atoi(string(label[len(label)-1]))
			buttons = append(buttons, Buttons{button, []int{a, b}, Replace})
		case label == "oct":
			buttons = append(buttons, Buttons{button, []int{}, Oct})
		case label == "bksp":
			buttons = append(buttons, Buttons{button, []int{}, Delete})
		}
	}

	return buttons
}
