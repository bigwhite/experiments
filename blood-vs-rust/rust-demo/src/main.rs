fn checksum(data: &[u64]) -> u64 {
    data.iter()
        .fold(0u64, |acc, &x| acc.wrapping_add(x))
}

fn main() {
    let data: Vec<u64> = (0..100_000)
        .collect();

    println!("{}", checksum(&data));
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_checksum() {
        assert_eq!(checksum(&[1, 2, 3]), 6);
        assert_eq!(checksum(&[]), 0);
    }
}
