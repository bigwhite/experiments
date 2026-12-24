fn main() {
    println!("calculate(2, 3) = {}", effects_rust::calculate(2, 3));

    match effects_rust::read_config() {
        Ok(text) => println!("config.txt = {text:?}"),
        Err(err) => println!("config.txt could not be read: {err}"),
    }
}
