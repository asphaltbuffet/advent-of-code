# [Day 2: Fulminating Farmland](https://adventofcode.com/2026/day/2)

<!-- These are helper text snippets to make the yearly readme consistent and easier...

[Day 2: Fulminating Farmland][rm2]
[Go][go2]

[rm2]: 02-fulminatingFarmland/README.md
[go2]: 02-fulminatingFarmland/go

-->

## Notes

The colors sit on a six-step ring, `r o y g b v`, and travel always moves
forward around it. The hop from one color to the next is
$(to-from+5)%6 + 1$, so going to the same color costs a full lap of 6.

**Part One.** Start at red and sum the hops along the instruction string in
order.

**Part Two.** The greedy choice (always take the longest remaining hop) never
needs simulating. From any color, the longest hop is to the same color (a full
lap of 6), so all repeats of the current color come first. After that, the next
best is the color just behind it in the cycle. Walking the cycle backward from
red therefore gives the answer in one pass over at most six colors. Skipping
colors that are absent matters, because otherwise the walk would "visit" them
and change the hop lengths.

## Go

Input is parsed once into ring positions (`strings.IndexByte` into `"roygbv"`),
and an unknown color returns an error instead of silently scoring 0. The
distance is arithmetic, $(to-from+5)%6 + 1$, replacing the old hand-written
36-entry nested map. Part one sums the hops from a red start. Part two counts
colors in one pass into a `[6]int` array, then visits them in reverse cycle
order (r, v, b, g, y, o), skipping absent ones and adding a full lap of 6 for
every repeat of a color.

```text
╭──────────────────────────────────────╮
│   2026 Day 2: Fulminating Farmland   │
╰──────────────────────────────────────╯

Solving (Go)…
1.0:  PASS             7.808µs
2.0:  PASS            11.371µs
```

## Rust

The distance is arithmetic on the ring: a `const fn` `match` maps each byte to
its cycle index, and $(to + 6 - from - 1) % 6 + 1$ gives the forward hop, with
a full lap for a repeat. Part one is a single `fold` over the input bytes that
carries `(total, from)`. Part two counts colors into a fixed `[u32; 6]` array,
then folds over the reverse-cycle order with absent colors filtered out.

```text
╭──────────────────────────────────────╮
│   2026 Day 2: Fulminating Farmland   │
╰──────────────────────────────────────╯

Solving (Rust)…
1.0:  PASS             1.341µs
2.0:  PASS             7.102µs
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

Solving (Python)…
1.0:  PASS            63.657µs
2.0:  PASS           114.679µs
```

## Run Times

![2026 day 2 exercise run-time graphs](run-times.png)
