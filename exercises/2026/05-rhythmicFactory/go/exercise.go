// Package exercises is the Advent of Code solution.
package exercises

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/asphaltbuffet/advent-of-code/internal/common"
)

// Exercise for Advent of Code 2026 day 5.
type Exercise struct {
	common.BaseExercise
}

type opKind uint8

const (
	opAppend opKind = iota
	opMul
	opDiv
	opReplace
	opOct
	opBksp
)

// button is one microwave button. For opAppend, b holds 10^digits(a).
type button struct {
	kind opKind
	a, b int
}

// maxDisplay is the largest value the four-digit screen can show.
const maxDisplay = 9999

// One returns the answer to the first part of the exercise.
func (e Exercise) One(instr string) (any, error) {
	buttons, err := parse(instr)
	if err != nil {
		return nil, err
	}

	seen := map[int]struct{}{}
	sum := 0
	explore(buttons, 3, func(v int) bool {
		if _, ok := seen[v]; ok {
			return false
		}
		seen[v] = struct{}{}
		sum += v
		return true
	})

	return sum, nil
}

// Two returns the answer to the second part of the exercise.
func (e Exercise) Two(instr string) (any, error) {
	buttons, err := parse(instr)
	if err != nil {
		return nil, err
	}

	var seen [maxDisplay + 1]bool
	sum := 0
	explore(buttons, -1, func(v int) bool {
		// Out-of-range results are no-ops: the display keeps its
		// (already visited) value, so they add nothing new.
		if v < 0 || v > maxDisplay || seen[v] {
			return false
		}
		seen[v] = true
		sum += v
		return true
	})

	return sum, nil
}

// explore runs a level-by-level BFS from 0 over button presses. visit is
// called for every produced value (including the start) and reports whether
// the value is new and should be expanded; it owns the visited set and any
// value cap. maxPresses < 0 means unlimited presses.
func explore(buttons []button, maxPresses int, visit func(int) bool) {
	if !visit(0) {
		return
	}

	frontier := []int{0}
	var next []int
	for depth := 0; len(frontier) > 0 && (maxPresses < 0 || depth < maxPresses); depth++ {
		next = next[:0]
		for _, v := range frontier {
			for _, btn := range buttons {
				if w := btn.apply(v); visit(w) {
					next = append(next, w)
				}
			}
		}
		frontier, next = next, frontier
	}
}

func (btn button) apply(v int) int {
	switch btn.kind {
	case opAppend:
		if v == 0 {
			return btn.a
		}
		return v*btn.b + btn.a
	case opMul:
		return v * btn.a
	case opDiv:
		return v / btn.a
	case opReplace:
		return replaceDigit(v, btn.a, btn.b)
	case opOct:
		return toOctalDigits(v)
	case opBksp:
		return v / 10
	}

	panic("unknown button kind")
}

// replaceDigit swaps every decimal digit from with to (0 has one digit, 0).
func replaceDigit(v, from, to int) int {
	if v == 0 {
		if from == 0 {
			return to
		}
		return 0
	}

	out, place := 0, 1
	for ; v > 0; v /= 10 {
		d := v % 10
		if d == from {
			d = to
		}
		out += d * place
		place *= 10
	}

	return out
}

// toOctalDigits reinterprets v's octal representation as a decimal number.
func toOctalDigits(v int) int {
	out, place := 0, 1
	for ; v > 0; v /= 8 {
		out += (v % 8) * place
		place *= 10
	}

	return out
}

func parse(instr string) ([]button, error) {
	fields := strings.Fields(instr)
	buttons := make([]button, 0, len(fields))

	for _, f := range fields {
		if len(f) < 3 || f[0] != '[' || f[len(f)-1] != ']' {
			return nil, fmt.Errorf("bad button %q", f)
		}

		btn, err := parseButton(f[1 : len(f)-1])
		if err != nil {
			return nil, fmt.Errorf("button %q: %w", f, err)
		}

		buttons = append(buttons, btn)
	}

	return buttons, nil
}

func parseButton(s string) (button, error) {
	switch {
	case s == "oct":
		return button{kind: opOct}, nil
	case s == "bksp":
		return button{kind: opBksp}, nil
	case s[0] == '*':
		n, err := strconv.Atoi(s[1:])
		return button{kind: opMul, a: n}, err
	case s[0] == '/':
		n, err := strconv.Atoi(s[1:])
		if err == nil && n == 0 {
			err = errors.New("division by zero")
		}
		return button{kind: opDiv, a: n}, err
	}

	if from, to, ok := strings.Cut(s, "->"); ok {
		if len(from) != 1 || len(to) != 1 {
			return button{}, errors.New("only single-digit replacements supported")
		}
		return button{kind: opReplace, a: int(from[0] - '0'), b: int(to[0] - '0')}, nil
	}

	n, err := strconv.Atoi(s)
	if err != nil {
		return button{}, err
	}

	pow := 10
	for p := n / 10; p > 0; p /= 10 {
		pow *= 10
	}

	return button{kind: opAppend, a: n, b: pow}, nil
}
