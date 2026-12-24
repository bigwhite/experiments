#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct TooBig {
    pub n: u64,
}

pub fn checked(n: u64) -> Result<u64, TooBig> {
    if n > 100 {
        Err(TooBig { n })
    } else {
        Ok(n)
    }
}

pub fn checked_twice(n: u64) -> Result<u64, TooBig> {
    let first = checked(n)?;
    let second = checked(n)?;
    Ok(first + second)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn checked_accepts_a_value_within_the_limit() {
        assert_eq!(checked(80), Ok(80));
    }

    #[test]
    fn checked_rejects_a_value_above_the_limit() {
        let result = match checked(120) {
            Err(TooBig { n }) => n,
            Ok(v) => panic!("expected TooBig, got {v}"),
        };

        assert_eq!(result, 120);
    }

    #[test]
    fn question_mark_propagates_failures() {
        assert_eq!(checked_twice(80), Ok(160));
        assert_eq!(checked_twice(120), Err(TooBig { n: 120 }));
    }

    #[test]
    fn unwrap_or_supplies_a_default() {
        assert_eq!(checked(80).unwrap_or(0), 80);
        assert_eq!(checked(120).unwrap_or(0), 0);
    }
}
