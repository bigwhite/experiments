use airlock_rust::{Action, Door, State, explore};

fn main() {
    match explore(true) {
        Ok(states) => println!("interlock on:  invariant holds ({states} reachable states)"),
        Err(trace) => println!("interlock on:  counterexample {trace:?}"),
    }

    match explore(false) {
        Ok(states) => println!("interlock off: invariant holds ({states} reachable states)"),
        Err(trace) => {
            let names: Vec<&str> = trace
                .iter()
                .map(|a| match a {
                    Action::Inner => "inner",
                    Action::Outer => "outer",
                })
                .collect();
            println!("interlock off: counterexample {names:?}");
        }
    }

    let both_open = State {
        inner: Door::Open,
        outer: Door::Open,
    };
    println!("safe(both open) = {}", airlock_rust::safe(both_open));
}
