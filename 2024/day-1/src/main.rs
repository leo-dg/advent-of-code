use std::{collections::HashMap, fs::read_to_string};

trait NumericString {
    fn to_i32(self) -> i32;
}

impl NumericString for &str {
    fn to_i32(self) -> i32 {
        self.parse::<i32>().unwrap_or_else(|_| panic!("String '{}' wasn't numeric.", self))
    }
}

fn read_lines(filename: &str) -> Vec<String> {
    read_to_string(filename)
        .unwrap()
        .lines()
        .map(String::from)
        .collect()
}

fn parse_pairs(lines: &[String]) -> (Vec<i32>, Vec<i32>) {
    let size = lines.len();

    let mut left_pairs = vec![0; size];
    let mut right_pairs = vec![0; size];

    for i in 0..size {
        let (left, right) = lines[i]
            .split_once("   ")
            .map(|x| (x.0.to_i32(), x.1.to_i32()))
            .unwrap();

        left_pairs[i] = left;
        right_pairs[i] = right;
    }

    (left_pairs, right_pairs)
}

fn find_total_distance(locations1: &[i32], locations2: &[i32]) -> i32 {
    if locations1.len() != locations2.len() {
        panic!("Location vectors must be same size.");
    }

    let mut total = 0;

    for i in 0..locations1.len() {
        total += (locations1[i] - locations2[i]).abs();
    }

    total
}

fn get_counts_by_number(numbers: &[i32]) -> HashMap<i32, i32> {
    let mut map = HashMap::<i32, i32>::new();

    for number in numbers {
        let count = map.entry(*number).or_insert(0);
        *count += 1;
    }

    map
}

fn find_similarity_score(numbers: &[i32], counts_by_number: &HashMap<i32, i32>) -> i32 {
    numbers
        .iter()
        .fold(0, |aggregate, current| {
            let score = match counts_by_number.get(current) {
                None => 0,
                Some(count) => current * count
            };

            score + aggregate
        })
}

fn main() {
    let lines = read_lines("./input.txt");

    // Day 1.
    let (mut locations1, mut locations2) = parse_pairs(&lines);

    locations1.sort();
    locations2.sort();

    let total_distance = find_total_distance(&locations1, &locations2);

    println!("Day 1: {}", total_distance);

    // Day 2.
    let counts_by_number = get_counts_by_number(&locations2);
    let score = find_similarity_score(&locations1, &counts_by_number);

    println!("Day 2: {}", score);
}
