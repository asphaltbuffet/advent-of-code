// Package exercises is the Advent of Code solution.
package exercises

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/asphaltbuffet/advent-of-code/internal/common"
	"golang.org/x/exp/constraints"
)

// Exercise for Advent of Code 2026 day 1.
type Exercise struct {
	common.BaseExercise
}

// One returns the answer to the first part of the exercise.
func (e Exercise) One(instr string) (any, error) {
	counts := make(map[int]int)
	for id := range strings.SplitSeq(instr, "\n") {
		n, err := strconv.Atoi(id)
		if err != nil {
			return nil, err
		}

		counts[n] += 1
	}

	c := topKeys(counts, 3)
	return c[0] * c[1] * c[2], nil
}

type kv[K comparable, V any] struct {
	Key   K
	Value V
}

func topKeys[K comparable, V constraints.Ordered](m map[K]V, n int) []K {
	pairs := make([]kv[K, V], 0, len(m))
	for k, v := range m {
		pairs = append(pairs, kv[K, V]{k, v})
	}

	slices.SortFunc(pairs, func(a, b kv[K, V]) int {
		return cmp.Compare(b.Value, a.Value) // descending
	})

	if n > len(pairs) {
		n = len(pairs)
	}
	keys := make([]K, n)
	for i := 0; i < n; i++ {
		keys[i] = pairs[i].Key
	}
	return keys
}

func bottomKeys[K comparable, V constraints.Ordered](m map[K]V, n int) []K {
	pairs := make([]kv[K, V], 0, len(m))
	for k, v := range m {
		pairs = append(pairs, kv[K, V]{k, v})
	}

	slices.SortFunc(pairs, func(a, b kv[K, V]) int {
		return cmp.Compare(a.Value, b.Value) // ascending: smallest first
	})

	if n > len(pairs) {
		n = len(pairs)
	}
	keys := make([]K, n)
	for i := 0; i < n; i++ {
		keys[i] = pairs[i].Key
	}
	return keys
}

// Two returns the answer to the second part of the exercise.
func (e Exercise) Two(instr string) (any, error) {
	counts := make(map[int]int)
	for id := range strings.SplitSeq(instr, "\n") {
		n, err := strconv.Atoi(id)
		if err != nil {
			return nil, err
		}

		counts[n] += 1
	}

	c := bottomKeys(counts, 3)
	return c[0] * c[1] * c[2], nil
}
