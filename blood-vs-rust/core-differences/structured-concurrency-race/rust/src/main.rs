#[tokio::main]
async fn main() {
    let start = std::time::Instant::now();
    let source = race_rust::first_response().await;
    println!(
        "first response came from {source} after {:?}",
        start.elapsed()
    );
}
