pub fn longer<'a>(x: &'a str, y: &'a str) -> &'a str {
    if x.len() >= y.len() {
        x
    } else {
        y
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn returns_the_longer_string() {
        assert_eq!(longer("blood", "rust"), "blood");
    }

    #[test]
    fn works_with_owned_strings() {
        let a = String::from("blood");
        let b = String::from("rust");

        let best = longer(&a, &b);
        assert_eq!(best, "blood");
    }

    #[test]
    fn equal_lengths_prefer_the_first_argument() {
        assert_eq!(longer("abc", "xyz"), "abc");
    }
}
