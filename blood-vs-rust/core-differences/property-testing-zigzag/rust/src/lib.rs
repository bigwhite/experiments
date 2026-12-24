pub fn zigzag_encode(n: u64) -> u64 {
    if n >> 63 == 1 {
        (n << 1) ^ u64::MAX
    } else {
        n << 1
    }
}

pub fn zigzag_decode(n: u64) -> u64 {
    if n & 1 == 1 {
        (n >> 1) ^ u64::MAX
    } else {
        n >> 1
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use proptest::prelude::*;

    proptest! {
        #[test]
        fn zigzag_round_trips(bits in any::<u64>()) {
            prop_assert_eq!(zigzag_decode(zigzag_encode(bits)), bits);
        }
    }

    #[test]
    fn boundary_values() {
        assert_eq!(zigzag_encode(0), 0);
        assert_eq!(zigzag_encode(1), 2);
        assert_eq!(zigzag_encode(u64::MAX), 1);
        assert_eq!(zigzag_decode(1), u64::MAX);
        assert_eq!(zigzag_decode(2), 1);
        assert_eq!(zigzag_decode(zigzag_encode(1 << 32)), 1 << 32);
    }
}
