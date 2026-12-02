# [Day 1: Dusty Shed](https://adventofcode.com/2026/day/1)

<!-- These are helper text snippets to make the yearly readme consistent and easier...

[Day 1: Dusty Shed][rm1]
[Go][go1]

[rm1]: 01-dustyShed/README.md
[go1]: 01-dustyShed/go

-->

## Go

```text
╭──────────────────────────────────────╮
│        2026 Day 1: Dusty Shed        │
╰──────────────────────────────────────╯

Testing (Go)…
1.0:  PASS             2.211µs
2.0:  PASS             9.826µs

Solving (Go)…
1.0:  PASS           121.168µs
2.0:  PASS           187.461µs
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

Testing (Rust)…
1.0:  PASS             2.424µs
2.0:  PASS             2.444µs

Solving (Rust)…
1.0:  PASS            44.605µs
2.0:  PASS            42.253µs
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

Testing (Python)…
1.0:  PASS            77.486µs
2.0:  PASS            68.902µs

Solving (Python)…
1.0:  PASS           492.334µs
2.0:  PASS           378.370µs
```

## 2026 Day 1 Run Times

![2026 day 1 exercise run-time graphs](run-times.png)
