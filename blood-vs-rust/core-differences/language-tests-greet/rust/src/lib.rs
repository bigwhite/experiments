pub fn greet(name: &str) -> String {
    format!("hello, {name}")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn greet_returns_the_expected_message() {
        assert_eq!(greet("blood"), "hello, blood");
    }

    #[test]
    fn greet_handles_an_empty_name() {
        assert_eq!(greet(""), "hello, ");
    }
}
