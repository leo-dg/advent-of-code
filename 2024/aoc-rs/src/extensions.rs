pub(crate) trait NumericString {
  fn to_i32(self) -> i32;
}

impl NumericString for &str {
  fn to_i32(self) -> i32 {
      self.parse::<i32>().unwrap_or_else(|_| panic!("String '{}' wasn't numeric.", self))
  }
}

pub(crate) trait VecExtension {
  fn skip_at(self, index: usize) -> Vec<i32>;
}

impl VecExtension for &Vec<i32> {
    fn skip_at(self, index: usize) -> Vec<i32> {
      self
        .iter()
        .enumerate()
        .filter(|(i, _)| *i != index)
        .map(|(_, v)| *v)
        .collect::<Vec<i32>>()
    }
}