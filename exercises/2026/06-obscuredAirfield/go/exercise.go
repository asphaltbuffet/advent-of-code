// Package exercises is the Advent of Code solution.
package exercises

import (
	"errors"
	"fmt"
	"math"

	"github.com/asphaltbuffet/advent-of-code/internal/common"
)

// Exercise for Advent of Code 2026 day 6.
type Exercise struct {
	common.BaseExercise
}

// graph is an undirected light-wiring graph in CSR form, indexed by light ID.
type graph struct {
	start []int32 // adj[start[v]:start[v+1]] are v's neighbors
	adj   []int32
	ids   []int32 // light IDs that appear in the manual
}

func (g *graph) neighbors(v int32) []int32 { return g.adj[g.start[v]:g.start[v+1]] }

// One returns the answer to the first part of the exercise.
func (e Exercise) One(instr string) (any, error) {
	g, err := parse(instr)
	if err != nil {
		return nil, err
	}

	l, err := g.layout()
	if err != nil {
		return nil, err
	}

	mid := (l.n - 1) / 2
	for _, v := range g.ids {
		if l.pos[v] == (point{mid, mid}) {
			return int(v), nil
		}
	}

	return nil, errors.New("no middle light found")
}

// Two returns the answer to the second part of the exercise.
func (e Exercise) Two(instr string) (any, error) {
	g, err := parse(instr)
	if err != nil {
		return nil, err
	}

	l, err := g.layout()
	if err != nil {
		return nil, err
	}

	anchors, target := anchorsFor(l.n)

	if int(target) >= len(l.pos) || !l.placed[target] {
		return nil, fmt.Errorf("light %d not in manual", target)
	}
	for id := int32(1); id <= 3; id++ {
		if int(id) >= len(l.pos) || !l.placed[id] {
			return nil, fmt.Errorf("anchor light %d not in manual", id)
		}
	}

	t, err := fit([3]point{l.pos[1], l.pos[2], l.pos[3]}, anchors)
	if err != nil {
		return nil, err
	}

	w := t.apply(l.pos[target])

	return fmt.Sprintf("%d,%d", w.x, w.y), nil
}

// anchorsFor returns the world positions of lights 1, 2 and 3 and the target
// light ID. The example grid is 3x3 and uses its own anchors and target.
func anchorsFor(n int32) ([3]point, int32) {
	if n == 3 {
		return [3]point{{11, 20}, {10, 22}, {12, 20}}, 7
	}

	return [3]point{{47, 30}, {29, 59}, {56, 35}}, 2026
}

type point struct{ x, y int32 }

func (p point) sub(q point) point { return point{p.x - q.x, p.y - q.y} }

// orientations are the 8 rotations/flips of the square as 2x2 integer
// matrices {a, b, c, d} mapping (x, y) to (a*x + b*y, c*x + d*y).
var orientations = [8][4]int32{
	{1, 0, 0, 1}, {0, -1, 1, 0}, {-1, 0, 0, -1}, {0, 1, -1, 0},
	{1, 0, 0, -1}, {-1, 0, 0, 1}, {0, 1, 1, 0}, {0, -1, -1, 0},
}

// transform maps grid (row, col) to world coordinates: origin + scale*M*(p - base).
type transform struct {
	m      [4]int32
	scale  int32
	base   point
	origin point
}

func (t transform) apply(p point) point {
	d := p.sub(t.base)
	return point{
		t.origin.x + t.scale*(t.m[0]*d.x+t.m[1]*d.y),
		t.origin.y + t.scale*(t.m[2]*d.x+t.m[3]*d.y),
	}
}

// fit finds the orientation and positive spacing that sends each grid
// position in grid onto the matching world position.
func fit(grid, world [3]point) (transform, error) {
	d := grid[1].sub(grid[0])
	w := world[1].sub(world[0])
	for _, m := range orientations {
		md := point{m[0]*d.x + m[1]*d.y, m[2]*d.x + m[3]*d.y}
		var s int32
		switch {
		case md.x != 0:
			s = w.x / md.x
		case md.y != 0:
			s = w.y / md.y
		}
		if s <= 0 {
			continue
		}
		t := transform{m: m, scale: s, base: grid[0], origin: world[0]}
		if t.apply(grid[1]) == world[1] && t.apply(grid[2]) == world[2] {
			return t, nil
		}
	}

	return transform{}, errors.New("no rotation/flip with uniform spacing fits the anchors")
}

// layout holds each light's (row, col) position in the n x n grid.
type layout struct {
	n      int32
	pos    []point // indexed by light ID
	placed []bool
}

// layout recovers grid positions. With corner A at (0,0) and an adjacent
// corner B at (0,n-1), a cell (r,c) has dA = r+c and dB = r+(n-1-c).
func (g *graph) layout() (layout, error) {
	n := int32(math.Round(math.Sqrt(float64(len(g.ids)))))
	if n*n != int32(len(g.ids)) || n%2 == 0 {
		return layout{}, fmt.Errorf("%d lights do not form an odd square grid", len(g.ids))
	}

	a := int32(-1)
	for _, v := range g.ids {
		if len(g.neighbors(v)) == 2 {
			a = v
			break
		}
	}
	if a < 0 {
		return layout{}, errors.New("no corner light found")
	}

	dA := g.bfs(a)

	b := int32(-1)
	for _, v := range g.ids {
		if dA[v] == n-1 && len(g.neighbors(v)) == 2 {
			b = v
			break
		}
	}
	if b < 0 {
		return layout{}, errors.New("no adjacent corner found")
	}

	dB := g.bfs(b)

	l := layout{n: n, pos: make([]point, len(dA)), placed: make([]bool, len(dA))}
	for _, v := range g.ids {
		l.pos[v] = point{(dA[v] + dB[v] - (n - 1)) / 2, (dA[v] - dB[v] + n - 1) / 2}
		l.placed[v] = true
	}

	return l, nil
}

// bfs returns hop distances from src, indexed by light ID (-1 if unreached).
func (g *graph) bfs(src int32) []int32 {
	dist := make([]int32, len(g.start)-1)
	for i := range dist {
		dist[i] = -1
	}
	queue := make([]int32, 0, len(g.ids))
	dist[src] = 0
	queue = append(queue, src)
	for i := 0; i < len(queue); i++ {
		v := queue[i]
		for _, w := range g.neighbors(v) {
			if dist[w] < 0 {
				dist[w] = dist[v] + 1
				queue = append(queue, w)
			}
		}
	}

	return dist
}

type edge struct{ a, b int32 }

// parse reads "id-n1,n2,..." lines into an undirected CSR graph. Edges may be
// listed from either end (or both); duplicates are removed.
func parse(instr string) (*graph, error) {
	edges, maxID := scanEdges(instr)
	if maxID < 0 {
		return nil, errors.New("empty input")
	}

	return buildCSR(edges, maxID+1), nil
}

// scanEdges tokenizes the manual into edges and reports the largest ID seen.
func scanEdges(instr string) ([]edge, int32) {
	var edges []edge
	maxID := int32(-1)

	src := int32(-1)
	num, inNum := int32(0), false
	flush := func() {
		if !inNum {
			return
		}
		maxID = max(maxID, num)
		if src < 0 {
			src = num
		} else {
			edges = append(edges, edge{src, num})
		}
		num, inNum = 0, false
	}

	for i := range len(instr) {
		switch c := instr[i]; {
		case c >= '0' && c <= '9':
			num = num*10 + int32(c-'0')
			inNum = true
		case c == '\n':
			flush()
			src = -1
		default: // '-', ',', '\r', ' '
			flush()
		}
	}
	flush()

	return edges, maxID
}

// buildCSR fills a CSR adjacency from edges, then dedupes each neighbor list
// in place via a stamp array.
func buildCSR(edges []edge, size int32) *graph {
	start := make([]int32, size+1)
	for _, e := range edges {
		start[e.a+1]++
		start[e.b+1]++
	}
	for v := range size {
		start[v+1] += start[v]
	}
	adj := make([]int32, start[size])
	fill := make([]int32, size)
	copy(fill, start[:size])
	for _, e := range edges {
		adj[fill[e.a]] = e.b
		fill[e.a]++
		adj[fill[e.b]] = e.a
		fill[e.b]++
	}

	stamp := make([]int32, size)
	for i := range stamp {
		stamp[i] = -1
	}
	out := int32(0)
	var ids []int32
	newStart := make([]int32, size+1)
	for v := range size {
		newStart[v] = out
		if start[v] == start[v+1] {
			continue
		}
		ids = append(ids, v)
		for _, w := range adj[start[v]:start[v+1]] {
			if stamp[w] != v {
				stamp[w] = v
				adj[out] = w
				out++
			}
		}
	}
	newStart[size] = out

	return &graph{start: newStart, adj: adj[:out], ids: ids}
}
