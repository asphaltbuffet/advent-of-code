// Package exercises is the Advent of Code solution.
package exercises

import (
	"strings"

	"github.com/asphaltbuffet/advent-of-code/internal/common"
)

// Exercise for Advent of Code 2026 day 4.
type Exercise struct {
	common.BaseExercise
}

// One returns the answer to the first part of the exercise.
func (e Exercise) One(instr string) (any, error) {
	var count int
	for line := range strings.SplitSeq(strings.TrimSpace(instr), "\n") {
		count += countMinInst(line)
	}

	return count, nil
}

// isValid reports whether a n-instruction list can print code.
func isValid(s string, n int) bool {
	seen := make([]byte, n) // seen[g] == 0 means "no known color yet"

	for j := 0; j < len(s); j++ {
		c := s[j]
		if c == '?' {
			continue
		}

		g := j % n
		switch seen[g] {
		case 0:
			seen[g] = c // first known color in this group
		case c:
			// matches, fine
		default:
			return false // two different known colors in one group
		}
	}

	return true
}

// countMinInst returns the smallest instruction set that is valid.
// n == len(code) always works, so the loop always ends.
func countMinInst(s string) int {
	for n := 1; ; n++ {
		if isValid(s, n) {
			return n
		}
	}
}

// Two returns the answer to the second part of the exercise.
func (e Exercise) Two(instr string) (any, error) {
	b := strings.ReplaceAll(instr, "\n", "")

	return countMinInst(b), nil
}
