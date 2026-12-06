# [Day 5: Rhythmic Factory](https://adventofcode.com/2026/day/5)

<!-- These are helper text snippets to make the yearly readme consistent and easier...

[Day 5: Rhythmic Factory][rm5]
[Go][go5]

[rm5]: 05-rhythmicFactory/README.md
[go5]: 05-rhythmicFactory/go

-->

## Notes

**Part One.** The BFS stops after three presses, and the visited set is
unbounded.

**Part Two.** Presses are unlimited, but the four-digit display can only show
0 through 9999. A press that would leave that range does nothing, so it adds
no new value. Visited values fit in a fixed `[10000]bool` array, and the BFS
ends when no new value appears.

## Go

```text
╭──────────────────────────────────────╮
│     2026 Day 5: Rhythmic Factory     │
╰──────────────────────────────────────╯

Solving (Go)…
1.0:  PASS            16.161µs
2.0:  PASS           615.414µs
```

## Run Times

![2026 day 5 exercise run-time graphs](run-times.png)
