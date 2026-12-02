// Package exercises is the Advent of Code solution.
package exercises

import (
	"strings"

	"github.com/asphaltbuffet/advent-of-code/internal/common"
)

// Exercise for Advent of Code 2026 day 2.
type Exercise struct {
	common.BaseExercise
}

// color order: roygbv
var colormap = map[rune]map[rune]int{
	'r': {'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5},
	'o': {'o': 6, 'y': 1, 'g': 2, 'b': 3, 'v': 4, 'r': 5},
	'y': {'y': 6, 'g': 1, 'b': 2, 'v': 3, 'r': 4, 'o': 5},
	'g': {'g': 6, 'b': 1, 'v': 2, 'r': 3, 'o': 4, 'y': 5},
	'b': {'b': 6, 'v': 1, 'r': 2, 'o': 3, 'y': 4, 'g': 5},
	'v': {'v': 6, 'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5},
}

// One returns the answer to the first part of the exercise.
func (e Exercise) One(instr string) (any, error) {
	var total int
	curr := 'r'

	for _, c := range instr {
		total += colormap[curr][c]
		curr = c
	}

	return total, nil
}

// Two returns the answer to the second part of the exercise.
func (e Exercise) Two(instr string) (any, error) {
	var total int
	curr := 'r'

	for _, c := range "rvbgyo" {
		n := strings.Count(instr, string(c))
		if n == 0 {
			continue
		}

		total += colormap[curr][c] + (n-1)*6
		curr = c
	}

	return total, nil
}
