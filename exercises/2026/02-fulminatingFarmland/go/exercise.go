// Package exercises is the Advent of Code solution.
package exercises

import (
	"fmt"
	"strings"

	"github.com/asphaltbuffet/advent-of-code/internal/common"
)

// Exercise for Advent of Code 2026 day 2.
type Exercise struct {
	common.BaseExercise
}

const (
	cycle = "roygbv" // waypoint colors in ring order
	lap   = len(cycle)
	start = 0 // the robot starts at red
)

// backward is the greedy visit order for part two: from red, walking the
// cycle backward makes every hop as long as possible (r, v, b, g, y, o).
var backward = [lap]int{0, 5, 4, 3, 2, 1}

// distance is the forward step count around the ring; a repeated color is a
// full lap.
func distance(from, to int) int {
	return (to-from+lap-1)%lap + 1
}

// parse converts the program into ring positions.
func parse(instr string) ([]int, error) {
	s := strings.TrimSpace(instr)
	colors := make([]int, len(s))

	for i := range len(s) {
		c := strings.IndexByte(cycle, s[i])
		if c < 0 {
			return nil, fmt.Errorf("invalid color %q at offset %d", s[i], i)
		}

		colors[i] = c
	}

	return colors, nil
}

// One returns the answer to the first part of the exercise.
func (e Exercise) One(instr string) (any, error) {
	colors, err := parse(instr)
	if err != nil {
		return nil, err
	}

	total, from := 0, start
	for _, to := range colors {
		total += distance(from, to)
		from = to
	}

	return total, nil
}

// Two returns the answer to the second part of the exercise.
func (e Exercise) Two(instr string) (any, error) {
	colors, err := parse(instr)
	if err != nil {
		return nil, err
	}

	var counts [lap]int
	for _, c := range colors {
		counts[c]++
	}

	total, from := 0, start
	for _, to := range backward {
		n := counts[to]
		if n == 0 {
			continue
		}

		total += distance(from, to) + (n-1)*lap
		from = to
	}

	return total, nil
}
