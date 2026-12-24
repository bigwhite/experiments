#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub enum Door {
    Shut,
    Cleared,
    Open,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct State {
    pub inner: Door,
    pub outer: Door,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub enum Action {
    Inner,
    Outer,
}

#[derive(Debug, Clone, Copy)]
pub struct Airlock {
    pub interlock: bool,
}

/// 安全不变量：两道门不能同时打开。
pub fn safe(s: State) -> bool {
    !(s.inner == Door::Open && s.outer == Door::Open)
}

/// 单扇门的状态转换。
pub fn advance(door: Door, other: Door, interlock: bool) -> Option<Door> {
    match door {
        Door::Shut => {
            if other == Door::Open {
                None
            } else {
                Some(Door::Cleared)
            }
        }
        Door::Cleared => {
            if interlock && other == Door::Open {
                return None;
            }
            Some(Door::Open)
        }
        Door::Open => Some(Door::Shut),
    }
}

/// 整个气闸室的状态转换。
pub fn next(m: Airlock, s: State, a: Action) -> Option<State> {
    match a {
        Action::Inner => {
            let d = advance(s.inner, s.outer, m.interlock)?;
            Some(State {
                inner: d,
                outer: s.outer,
            })
        }
        Action::Outer => {
            let d = advance(s.outer, s.inner, m.interlock)?;
            Some(State {
                inner: s.inner,
                outer: d,
            })
        }
    }
}

/// 当前状态下允许执行的动作（对应 Blood 的 `Model.actions`）。
pub fn actions(m: Airlock, s: State) -> Vec<Action> {
    let mut out = Vec::new();
    if next(m, s, Action::Inner).is_some() {
        out.push(Action::Inner);
    }
    if next(m, s, Action::Outer).is_some() {
        out.push(Action::Outer);
    }
    out
}

/// 穷举所有可达状态（对应 Blood 的 `verify.spec(...).try_explore(...)`）。
///
/// 所有可达状态都满足不变量时返回 `Ok(可达状态数)`；
/// 否则返回从初始状态到某个违规状态的最短动作序列。
pub fn explore(interlock: bool) -> Result<usize, Vec<Action>> {
    use std::collections::{HashMap, HashSet, VecDeque};

    let model = Airlock { interlock };
    let init = State {
        inner: Door::Shut,
        outer: Door::Shut,
    };

    let mut seen: HashSet<State> = HashSet::new();
    let mut parent: HashMap<State, (State, Action)> = HashMap::new();
    let mut queue: VecDeque<State> = VecDeque::new();

    seen.insert(init);
    queue.push_back(init);

    while let Some(s) = queue.pop_front() {
        if !safe(s) {
            let mut trace = Vec::new();
            let mut cur = s;
            while let Some(&(prev, act)) = parent.get(&cur) {
                trace.push(act);
                cur = prev;
            }
            trace.reverse();
            return Err(trace);
        }

        for action in actions(model, s) {
            if let Some(ns) = next(model, s, action) {
                if seen.insert(ns) {
                    parent.insert(ns, (s, action));
                    queue.push_back(ns);
                }
            }
        }
    }

    Ok(seen.len())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn airlock_with_interlock_never_opens_both_doors() {
        let states = explore(true).expect("interlock should keep the invariant");
        assert_eq!(states, 8);
    }

    #[test]
    fn airlock_without_interlock_reaches_both_doors_open() {
        let trace = explore(false).expect_err("without the interlock both doors can open");
        assert!(!trace.is_empty());

        // 回放 BFS 找到的最短反例路径，确认终点确实违规。
        let model = Airlock { interlock: false };
        let mut state = State {
            inner: Door::Shut,
            outer: Door::Shut,
        };
        for action in &trace {
            state = next(model, state, *action).expect("trace step must be legal");
        }

        assert_eq!(
            state,
            State {
                inner: Door::Open,
                outer: Door::Open
            }
        );
        assert!(!safe(state));
    }
}
