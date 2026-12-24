fn main() {
    for n in [0u64, 1, 2, u64::MAX] {
        let encoded = zigzag_rust::zigzag_encode(n);
        let decoded = zigzag_rust::zigzag_decode(encoded);
        println!("{n} -> {encoded} -> {decoded}");
    }
}
