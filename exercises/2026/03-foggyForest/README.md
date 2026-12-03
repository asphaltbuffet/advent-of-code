# [Day 3: Foggy Forest](https://adventofcode.com/2026/day/3)

<!-- These are helper text snippets to make the yearly readme consistent and easier...

[Day 3: Foggy Forest][rm3]
[Go][go3]

[rm3]: 03-foggyForest/README.md
[go3]: 03-foggyForest/go

-->

## Notes

**Part One.** Only axis-aligned squares count. Each tree is treated as a
top-left corner, and every side length that still fits in the grid is checked
for trees at the other three corners.

**Part Two.** Tilted squares count too. Each tree is again a starting corner,
and the square is described by an edge vector $v = (x, y)$ with $x ≥ 1$ and
$y ≥ 0$, plus its 90° rotation $w = (-y, x)$. The square counts when there are
trees at $p+v$, $p+v+w$ and $p+w$. Restricting $v$ to that quadrant means
each square is found from exactly one corner, so nothing is double counted.
This is a brute-force scan of every tree against every edge vector, which is
why part two takes far longer than part one.

## Go

```text
╭──────────────────────────────────────╮
│       2026 Day 3: Foggy Forest       │
╰──────────────────────────────────────╯

Solving (Go)…
1.0:  PASS             2.042ms
2.0:  PASS           190.648ms
```

## Run Times

![2026 day 3 exercise run-time graphs](run-times.png)
