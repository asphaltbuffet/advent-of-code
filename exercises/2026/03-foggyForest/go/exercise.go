// Package exercises is the Advent of Code solution.
package exercises

import (
	"strings"

	"github.com/asphaltbuffet/advent-of-code/internal/common"
)

// Exercise for Advent of Code 2026 day 3.
type Exercise struct {
	common.BaseExercise
}

type Point struct {
	X, Y int
}

func parse(s string) (map[Point]bool, int, int) {
	trees := make(map[Point]bool)
	lines := strings.Split(s, "\n")
	w, h := len(lines[0]), len(lines)

	for y, line := range lines {
		for x, c := range line {
			if c == '#' {
				trees[Point{X: x, Y: y}] = true
			}
		}
	}

	return trees, w, h
}

// One returns the answer to the first part of the exercise.
func (e Exercise) One(instr string) (any, error) {
	t, w, h := parse(instr)
	var count int

	for p := range t {
		maxSize := min(h-p.Y, w-p.X)

		for i := 1; i <= maxSize; i++ {
			if t[Point{p.X + i, p.Y + i}] &&
				t[Point{p.X, p.Y + i}] &&
				t[Point{p.X + i, p.Y}] {
				count++
			}
		}
	}

	return count, nil
}

// Two returns the answer to the second part of the exercise.
func (e Exercise) Two(instr string) (any, error) {
	t, w, h := parse(instr)
	var count int

	for p := range t {
		maxX := w - p.X
		maxY := h - p.Y

		for x := 1; x <= maxX; x++ {
			for y := range maxY {
				v := Point{x, y}
				w := Point{-v.Y, v.X}

				if t[Point{p.X + v.X, p.Y + v.Y}] &&
					t[Point{p.X + v.X + w.X, p.Y + v.Y + w.Y}] &&
					t[Point{p.X + w.X, p.Y + w.Y}] {
					count++
				}
			}
		}
	}

	return count, nil
}
