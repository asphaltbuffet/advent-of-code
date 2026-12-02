from collections import Counter
from heapq import nsmallest
from math import prod
from operator import itemgetter

from aocpy import BaseExercise


# Exercise for Advent of Code 2026 day 1.
class Exercise(BaseExercise):
    @staticmethod
    def one(instr: str) -> int:
        counts = Counter(map(int, instr.split()))
        return prod(n for n, _ in counts.most_common(3))

    @staticmethod
    def two(instr: str) -> int:
        counts = Counter(map(int, instr.split()))
        return prod(n for n, _ in nsmallest(3, counts.items(), key=itemgetter(1)))
