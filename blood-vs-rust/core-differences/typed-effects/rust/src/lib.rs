use std::fs;

pub fn calculate(a: u64, b: u64) -> u64 {
    a + b
}

pub fn read_config() -> Result<String, std::io::Error> {
    fs::read_to_string("config.txt")
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::path::{Path, PathBuf};
    use std::sync::Mutex;

    // 这些测试会临时切换进程工作目录，因此串行执行。
    static CWD_LOCK: Mutex<()> = Mutex::new(());

    struct RestoreCwd(PathBuf);

    impl Drop for RestoreCwd {
        fn drop(&mut self) {
            let _ = std::env::set_current_dir(&self.0);
        }
    }

    struct TempDir(PathBuf);

    impl TempDir {
        fn new(name: &str) -> Self {
            let dir =
                std::env::temp_dir().join(format!("effects_rust_{name}_{}", std::process::id()));
            let _ = fs::remove_dir_all(&dir);
            fs::create_dir_all(&dir).unwrap();
            Self(dir)
        }

        fn path(&self) -> &Path {
            &self.0
        }
    }

    impl Drop for TempDir {
        fn drop(&mut self) {
            let _ = fs::remove_dir_all(&self.0);
        }
    }

    fn in_dir<T>(dir: &TempDir, f: impl FnOnce() -> T) -> T {
        let original = std::env::current_dir().unwrap();
        let _restore = RestoreCwd(original);
        std::env::set_current_dir(dir.path()).unwrap();
        f()
    }

    #[test]
    fn calculate_only_depends_on_its_inputs() {
        assert_eq!(calculate(2, 3), 5);
    }

    #[test]
    fn read_config_reads_a_file() {
        let _guard = CWD_LOCK.lock().unwrap();
        let dir = TempDir::new("present");
        fs::write(dir.path().join("config.txt"), "mode=fast\n").unwrap();

        let text = in_dir(&dir, || read_config().unwrap());
        assert_eq!(text, "mode=fast\n");
    }

    #[test]
    fn read_config_errors_when_the_file_is_missing() {
        let _guard = CWD_LOCK.lock().unwrap();
        let dir = TempDir::new("missing");

        let result = in_dir(&dir, read_config);
        assert!(result.is_err());
    }
}
