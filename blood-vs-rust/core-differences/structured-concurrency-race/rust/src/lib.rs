use std::time::Duration;

pub async fn primary() -> &'static str {
    tokio::time::sleep(Duration::from_millis(40)).await;
    "primary"
}

pub async fn replica() -> &'static str {
    tokio::time::sleep(Duration::from_millis(10)).await;
    "replica"
}

/// 并发执行两个请求，返回最先完成的结果；另一个 future 被取消。
pub async fn first_response() -> &'static str {
    tokio::select! {
        s = primary() => s,
        s = replica() => s,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicBool, Ordering};
    use std::sync::Arc;

    #[tokio::test(start_paused = true)]
    async fn the_faster_replica_responds_first() {
        let source = first_response().await;
        assert_eq!(source, "replica");
    }

    #[tokio::test(start_paused = true)]
    async fn swapped_timings_pick_the_other_replica() {
        let source = tokio::select! {
            s = async {
                tokio::time::sleep(Duration::from_millis(10)).await;
                "primary"
            } => s,
            s = async {
                tokio::time::sleep(Duration::from_millis(40)).await;
                "replica"
            } => s,
        };

        assert_eq!(source, "primary");
    }

    #[tokio::test(start_paused = true)]
    async fn losing_task_is_cancelled_when_select_returns() {
        let primary_finished = Arc::new(AtomicBool::new(false));
        let flag = primary_finished.clone();

        let winner = tokio::select! {
            s = async move {
                tokio::time::sleep(Duration::from_millis(40)).await;
                flag.store(true, Ordering::SeqCst);
                "primary"
            } => s,
            s = async {
                tokio::time::sleep(Duration::from_millis(10)).await;
                "replica"
            } => s,
        };

        assert_eq!(winner, "replica");

        // 虚拟时间再推进 100ms：被丢弃的 40ms 分支不会再运行。
        tokio::time::sleep(Duration::from_millis(100)).await;
        assert!(!primary_finished.load(Ordering::SeqCst));
    }

    #[tokio::test(start_paused = true)]
    async fn join_set_waits_for_all_tasks_in_the_scope() {
        // JoinSet 是 Rust 侧更接近“结构化并发”的工具：
        // 作用域结束前，所有子任务都会在这里被等待（join）。
        let mut set = tokio::task::JoinSet::new();
        set.spawn(async {
            tokio::time::sleep(Duration::from_millis(10)).await;
            "primary"
        });
        set.spawn(async {
            tokio::time::sleep(Duration::from_millis(40)).await;
            "replica"
        });

        let mut results = Vec::new();
        while let Some(joined) = set.join_next().await {
            results.push(joined.unwrap());
        }
        results.sort();

        assert_eq!(results, vec!["primary", "replica"]);
    }
}
