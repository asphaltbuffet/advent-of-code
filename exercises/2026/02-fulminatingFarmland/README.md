# [Day 2: Fulminating Farmland](https://adventofcode.com/2026/day/2)

<!-- These are helper text snippets to make the yearly readme consistent and easier...

[Day 2: Fulminating Farmland][rm2]
[Go][go2]

[rm2]: 02-fulminatingFarmland/README.md
[go2]: 02-fulminatingFarmland/go

-->

## Go

Input is parsed once into ring positions (`strings.IndexByte` into `"roygbv"`),
and an unknown color returns an error instead of silently scoring 0. The
distance is arithmetic, `(to-from+5)%6 + 1`, replacing the old hand-written
36-entry nested map. Part one sums the hops from a red start. Part two counts
colors in one pass into a `[6]int` array, then visits them in reverse cycle
order (r, v, b, g, y, o), skipping absent ones and adding a full lap of 6 for
every repeat of a color.

```text
╭──────────────────────────────────────╮
│   2026 Day 2: Fulminating Farmland   │
╰──────────────────────────────────────╯

Testing (Go)…
1.0:  PASS             0.918µs
1.1:  PASS             1.326µs
1.2:  PASS             2.366µs
1.3:  PASS             3.349µs
2.0:  PASS             1.632µs
2.1:  PASS             2.079µs
2.2:  PASS             1.902µs
2.3:  PASS            23.521µs

Solving (Go)…
1.0:  PASS            15.243µs
2.0:  PASS            15.492µs
```

## Rust

The distance is arithmetic on the ring: a `const fn` `match` maps each byte to
its cycle index, and `(to + 6 - from - 1) % 6 + 1` gives the forward hop, with
a full lap for a repeat. Part one is a single `fold` over the input bytes that
carries `(total, from)`. Part two counts colors into a fixed `[u32; 6]` array,
then folds over the reverse-cycle order with absent colors filtered out.

```text
╭──────────────────────────────────────╮
│   2026 Day 2: Fulminating Farmland   │
╰──────────────────────────────────────╯

Testing (Rust)…
1.0:  PASS             0.234µs
1.1:  PASS             0.220µs
1.2:  PASS             0.389µs
1.3:  PASS             0.191µs
2.0:  PASS             0.343µs
2.1:  PASS             0.915µs
2.2:  PASS             0.922µs
2.3:  PASS             0.849µs

Solving (Rust)…
1.0:  PASS             1.236µs
2.0:  PASS             6.939µs
```

## Python

A `DISTANCE` dict keyed by `(from, to)` pairs is built once from the
modular-arithmetic formula. A shared `travel` helper then sums
`map(DISTANCE.__getitem__, pairwise("r" + path))`, so the hot loop runs in C.
Part one travels the raw instructions. Part two uses a `Counter`, travels the
present colors in reverse-cycle order, and adds a full lap for each of the
`counts.total() - len(order)` repeats.

```text
╭──────────────────────────────────────╮
│   2026 Day 2: Fulminating Farmland   │
╰──────────────────────────────────────╯

Testing (Python)…
1.0:  PASS             4.768µs
1.1:  PASS             5.483µs
1.2:  PASS            12.397µs
1.3:  PASS             9.059µs
2.0:  PASS            70.571µs
2.1:  PASS            17.642µs
2.2:  PASS            25.987µs
2.3:  PASS            18.596µs

Solving (Python)…
1.0:  PASS            85.353µs
2.0:  PASS            85.830µs
```

## Notes

Part two's greedy choice (always take the longest remaining hop) never needs
simulating. From any color, the longest hop is to the same color (a full lap
of 6), so all repeats of the current color come first. After that, the next
best is the color just behind it in the cycle. Walking the cycle backward from
red therefore gives the answer in one pass over at most six colors. Skipping
colors that are absent matters, because otherwise the walk would "visit" them
and change the hop lengths.

## 2026 Day 2 Run Times


![2026 day 2 exercise run-time graphs](run-times.png)
