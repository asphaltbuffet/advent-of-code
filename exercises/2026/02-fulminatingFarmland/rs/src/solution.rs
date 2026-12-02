// Solution for Advent of Code 2026 day 2.
//
// The colors form the cycle `roygbv`, so the distance from one waypoint to the
// next is just the forward step count around a ring of six, with a full lap
// (6) when the color repeats. Part two reorders the instructions greedily
// (always the longest remaining hop); that is the same as visiting the colors
// once in reverse cycle order, paying a full lap for every repeat.

const LAP: u32 = 6;

/// Position of a color in the `roygbv` cycle.
const fn index(color: u8) -> u32 {
    match color {
        b'r' => 0,
        b'o' => 1,
        b'y' => 2,
        b'g' => 3,
        b'b' => 4,
        b'v' => 5,
        _ => panic!("unknown color"),
    }
}

/// Forward distance around the ring; a repeated color costs a full lap.
const fn distance(from: u32, to: u32) -> u32 {
    (to + LAP - from - 1) % LAP + 1
}

fn colors(input: &str) -> impl Iterator<Item = u32> + '_ {
    input.trim_ascii().bytes().map(index)
}

pub fn part_one(input: &str) -> String {
    colors(input)
        .fold((0, index(b'r')), |(total, from), to| {
            (total + distance(from, to), to)
        })
        .0
        .to_string()
}

pub fn part_two(input: &str) -> String {
    let mut counts = [0u32; LAP as usize];
    colors(input).for_each(|c| counts[c as usize] += 1);

    // r, v, b, g, y, o: walking the cycle backward maximizes every hop.
    [0, 5, 4, 3, 2, 1]
        .into_iter()
        .filter(|&c| counts[c as usize] > 0)
        .fold((0, index(b'r')), |(total, from), to| {
            let n = counts[to as usize];
            (total + distance(from, to) + LAP * (n - 1), to)
        })
        .0
        .to_string()
}
