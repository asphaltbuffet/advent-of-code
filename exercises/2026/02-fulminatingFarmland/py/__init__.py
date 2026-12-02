from collections import Counter
from itertools import pairwise

from aocpy import BaseExercise

CYCLE = "roygbv"
INDEX = {c: i for i, c in enumerate(CYCLE)}
LAP = len(CYCLE)


# Forward steps around the color ring for every (from, to) pair; a repeated
# color is a full lap. Built once so the hot loop is a plain dict lookup.
DISTANCE = {(a, b): (INDEX[b] - INDEX[a] - 1) % LAP + 1 for a in CYCLE for b in CYCLE}


def travel(path: str) -> int:
    """Total distance walking `path` from a red start."""
    return sum(map(DISTANCE.__getitem__, pairwise("r" + path)))


# Exercise for Advent of Code 2026 day 2.
class Exercise(BaseExercise):
    @staticmethod
    def one(instr: str) -> int:
        return travel(instr.strip())

    @staticmethod
    def two(instr: str) -> int:
        counts = Counter(instr.strip())
        # Walking the cycle backward from red (r, v, b, g, y, o) makes every
        # hop as long as possible; repeats of a color each cost a full lap.
        order = [c for c in "rvbgyo" if c in counts]
        return travel("".join(order)) + LAP * (counts.total() - len(order))
