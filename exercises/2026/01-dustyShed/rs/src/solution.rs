// Solution for Advent of Code 2026 day 1.
//
// Count how often each id appears, then multiply the three most (part one) or
// least (part two) frequent ids. Instead of hashing, sort the ids and take
// run lengths; `select_nth_unstable_by_key` then finds the three extremes in
// linear time without sorting the whole frequency table.

use std::cmp::Reverse;

/// Returns (frequency, id) for every distinct id in the input.
fn frequencies(input: &str) -> Vec<(usize, u64)> {
    let mut ids: Vec<u64> = input
        .as_bytes()
        .split(|&b| b == b'\n')
        .map(<[u8]>::trim_ascii)
        .filter(|line| !line.is_empty())
        .map(|line| line.iter().fold(0, |n, &d| n * 10 + u64::from(d - b'0')))
        .collect();
    ids.sort_unstable();
    ids.chunk_by(|a, b| a == b)
        .map(|run| (run.len(), run[0]))
        .collect()
}

/// Product of the ids of the first three entries after partial selection.
fn product_of_three<K: Ord>(
    mut freq: Vec<(usize, u64)>,
    key: impl FnMut(&(usize, u64)) -> K,
) -> String {
    freq.select_nth_unstable_by_key(2, key);
    freq[..3]
        .iter()
        .map(|&(_, id)| id)
        .product::<u64>()
        .to_string()
}

pub fn part_one(input: &str) -> String {
    product_of_three(frequencies(input), |&(n, _)| Reverse(n))
}

pub fn part_two(input: &str) -> String {
    product_of_three(frequencies(input), |&(n, _)| n)
}
