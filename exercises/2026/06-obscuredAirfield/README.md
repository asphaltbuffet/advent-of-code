# [Day 6: Obscured Airfield](https://adventofcode.com/2026/day/6)

<!-- These are helper text snippets to make the yearly readme consistent and easier...

[Day 6: Obscured Airfield][rm6]
[Go][go6]

[rm6]: 06-obscuredAirfield/README.md
[go6]: 06-obscuredAirfield/go

-->

## Notes

**Part One.** A corner light is any light with exactly two neighbors. A BFS
from one corner, A, finds an adjacent corner, B, as the other degree-2 light at
distance n−1. With A at $(0,0)$ and B at $(0,n−1)$, every light's two BFS
distances give its exact position: $r = (dA+dB−(n−1))/2$ and
$c = (dA−dB+n−1)/2$. The answer is the ID of the light at the center cell.

**Part Two.** Lights 1, 2 and 3 have known world positions $(47,30)$, $(29,59)$ and
$(56,35)$. The fit tries all 8 rotations/flips of the recovered grid, derives an
integer spacing from the first anchor pair, and translates onto anchor 1; it
accepts only a transform that places all three anchors exactly. For this input
that is spacing 1, identity orientation, and a translation of $+(20,26)$. The
answer is the world position of light 2026.

## Go

```text
╭──────────────────────────────────────╮
│    2026 Day 6: Obscured Airfield     │
╰──────────────────────────────────────╯

Solving (Go)…
1.0:  PASS           226.240µs
2.0:  PASS           207.502µs
```

## Visualization

![Wiring manual laid out as a grid](wiring.svg)

## Run Times

![2026 day 6 exercise run-time graphs](run-times.png)
