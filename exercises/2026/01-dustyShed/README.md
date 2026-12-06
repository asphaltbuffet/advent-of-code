# [Day 1: Dusty Shed](https://adventofcode.com/2026/day/1)

<!-- These are helper text snippets to make the yearly readme consistent and easier...

[Day 1: Dusty Shed][rm1]
[Go][go1]

[rm1]: 01-dustyShed/README.md
[go1]: 01-dustyShed/go

-->

## Notes

**Part One.** Count how often each ID appears, then take the three most
frequent IDs and multiply them together.

**Part Two.** Same frequency table, but take the three least frequent IDs
instead. The Go version builds the table in a map and sorts the
`(id, count)` pairs by count (descending for part one, ascending for part two);
the Rust and Python versions avoid the full sort, as described below.

## Go

```text
╭──────────────────────────────────────╮
│        2026 Day 1: Dusty Shed        │
╰──────────────────────────────────────╯

Solving (Go)…
1.0:  PASS           110.770µs
2.0:  PASS            96.128µs
```

## Rust

Rather than hashing, the ids are parsed straight from the input bytes, sorted,
and collapsed into `(frequency, id)` runs with `chunk_by`. A single
`select_nth_unstable_by_key` call then pulls the three most (or, with the key
flipped, least) frequent ids to the front in linear time, so the frequency
table is never fully sorted. The product is an exact `u64` iterator fold.

```text
╭──────────────────────────────────────╮
│        2026 Day 1: Dusty Shed        │
╰──────────────────────────────────────╯

Solving (Rust)…
1.0:  PASS            53.010µs
2.0:  PASS            54.159µs
```

## Python

`Counter(map(int, instr.split()))` builds the frequency table in one line.
Part one is just `most_common(3)`; part two uses `heapq.nsmallest` on the
counts, so neither part sorts the whole table, and `math.prod` multiplies the
three ids.

```text
╭──────────────────────────────────────╮
│        2026 Day 1: Dusty Shed        │
╰──────────────────────────────────────╯

Solving (Python)…
1.0:  PASS           338.315µs
2.0:  PASS           323.057µs
```

## Run Times

![2026 day 1 exercise run-time graphs](run-times.png)
