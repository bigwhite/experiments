use longer_rust::longer;

fn main() {
    let a = String::from("blood");
    let b = String::from("rust");

    let best = longer(&a, &b);
    println!("{best}");
}
