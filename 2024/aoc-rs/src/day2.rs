use std::path::absolute;

use crate::extensions::NumericString;
use crate::extensions::VecExtension;

fn is_safe(report: &Vec<i32>) -> bool {
  let (first, last) = (report.first().unwrap(), report.last().unwrap());

  if first == last {
    return false
  }

  let increasing = first < last;

  report
    .iter()
    .enumerate()
    .all(|(index, current)| {
      if index == report.len() - 1 {
        return true
      }

      is_safe_diff(*current, report[index + 1], increasing)
    })
}

fn is_safe2(report: &Vec<i32>, increasing: bool) -> bool {
  println!("{:?}\n", report);

  let s = report
    .iter()
    .enumerate()
    .all(|(i, n)| {
      if i == report.len() - 1 {
        return true
      }

      is_safe_diff(*n, report[i + 1], increasing)
    });

  println!("Safe? {}", s);

  s
}


fn is_safe_with_skip(report: &Vec<i32>, diffs: &Vec<i32>) -> bool {
  let bad_diff_index = diffs.iter().position(|&d| d < 1 || d > 3).unwrap();

  if bad_diff_index == diffs.len() - 1 {
    let updated_report = report.skip_at(report.len() - 1);
    println!("Skipped [{}]", report.len()-1);

    return is_safe2(&updated_report, true);
  }

  if bad_diff_index == diffs.len() - 2 {
    let updated_report = report.skip_at(bad_diff_index + 1);
    println!("Skipped [{}]", bad_diff_index + 1);

    return is_safe2(&updated_report, true)
  }

  let next_diff_index = bad_diff_index + 1;
  let neighbour_diff = diffs[next_diff_index];

  if is_safe_number(neighbour_diff, true) {
    let updated_report = report.skip_at(bad_diff_index);
    println!("Skipped [{}]", bad_diff_index);

    return is_safe2(&updated_report, true)
  }

  let updated_report = report.skip_at(next_diff_index);
  println!("Skipped [{}]", next_diff_index);

  return  is_safe2(&updated_report, true);
}

fn is_safe_dampened(report: &Vec<i32>) -> bool {
  let diffs = report
    .iter()
    .enumerate()
    .take(report.len() - 1)
    .map(|(i, n)| report[i + 1] - n)
    .collect::<Vec<i32>>();

  let increasing_count = diffs
    .iter()
    .filter(|n| **n >= 1 && **n <= 3)
    .count();

  if increasing_count == diffs.len() {
    return true
  }

  // There can be 2 out of range diffs at max.
  if increasing_count >= diffs.len() - 2 {
    println!("===\n{:?}", report);
    println!("{:?} - increasing count {} - report len {} ", diffs, increasing_count, report.len());

    return is_safe_with_skip(report, &diffs);
  }

  let decreasing_count = diffs
    .iter()
    .filter(|n| **n <= -1 && **n >= -3)
    .count();

  if decreasing_count == diffs.len() {
    return true
  }

  if decreasing_count >= diffs.len() - 2 {
    println!("===\n{:?}", report);
    println!("{:?} - decreasing count {} - report len {} ", diffs, decreasing_count, report.len());

    let mut reversed_report = report.clone();
    
    let mut reversed_diffs = diffs
      .clone()
      .iter()
      .map(|v| v * -1)
      .collect::<Vec<i32>>();

    reversed_report.reverse();
    reversed_diffs.reverse();

    println!("reversed {:?}", reversed_report);
    println!("reversed {:?}", reversed_diffs);

    return is_safe_with_skip(&reversed_report, &reversed_diffs)
  }

  false
}

fn is_safe_diff(current: i32, next: i32, increasing: bool) -> bool {
  let diff = if increasing { next - current } else { current - next };

  is_safe_number(diff, increasing)
}

fn is_safe_number(n: i32, is_positive: bool) -> bool {
  if is_positive { 
    return n >= 1 && n <= 3
  }
  
  return n <= -1 && n >= -3
}


fn to_i32s(line: &String) -> Vec<i32> {
  line
    .split_whitespace()
    .map(|x| x.to_i32())
    .collect()
}

pub fn solve(input_fp: &str) {
  let lines = crate::file_helpers::read_lines(input_fp);

  let all_reports = lines
    .iter()
    .map(|line| to_i32s(line));

  let safe_reports_count = all_reports
    .clone()
    .filter(|report| is_safe(report))
    .count();

  println!("Day 1: {}", safe_reports_count);

  let dampened_reports_count = all_reports
    .clone()
    .filter(|report| is_safe_dampened(report))
    .count();

  println!("Day 2: {}", dampened_reports_count);
}