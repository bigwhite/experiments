#!/usr/bin/env python3
"""Controlled Blood 0.0.19 vs Rust 1.97.1 experiment harness.

Every run gets its own fresh project copy and its own caches:
  * Rust: project-local target/ (cargo).
  * Blood: project-local --db dir + isolated XDG_CACHE_HOME (user cache).
The installed toolchain's precompiled std (Rust sysroot / Blood std-store)
is shared and NOT counted as project build artifacts.

Source of truth for the example:
  Rust  : article's src/main.rs (100_000 rows)
  Blood : article's main.blood adapted to v0.0.19 syntax, same 100_000 rows
"""
import json
import os
import shutil
import statistics
import subprocess
import sys
import time
from pathlib import Path

ROOT = Path(".")
WORK = ROOT / "work"
REPS = 5

PATH = os.environ["PATH"]
BLOOD_BIN = str(Path.home() / ".blood/bin")
ENV_BASE = dict(os.environ, PATH=f"{BLOOD_BIN}:{PATH}")

RUST_SRC = r'''fn checksum(data: &[u64]) -> u64 {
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
'''

RUST_CARGO_TOML = '''[package]
name = "rust_demo"
version = "0.1.0"
edition = "2024"

[dependencies]
'''

BLOOD_SRC = '''namespace blood_demo

fn checksum(data: [u64]) -> u64 {
    let sum = 0
    for x in data {
        sum = sum + x
    }
    sum
}

pub fn main() needs { std.sys.Stdio } fails { std.sys.IoError } {
    let data = Vec.with_capacity<u64>(100_000)
    for i in 0..100_000 {
        data.push(i)
    }
    std.sys.Stdio.write_out("${checksum(data)}\\n")?
}

test "checksum works" {
    assert checksum([1, 2, 3]) == 6
    assert checksum([]) == 0
}
'''

BLOOD_PKG = '''Package {
    name: "blood_demo"
    version: "0.1.0"
    entry: "blood_demo.main"
}
'''

RUST_OLD = "acc.wrapping_add(x)"
RUST_NEW = "acc.wrapping_add(x.wrapping_mul(2))"
BLOOD_OLD = "sum = sum + x"
BLOOD_NEW = "sum = sum + (x * 2)"


def fresh_rust(run_dir: Path):
    proj = run_dir / "proj"
    (proj / "src").mkdir(parents=True)
    (proj / "Cargo.toml").write_text(RUST_CARGO_TOML)
    (proj / "src/main.rs").write_text(RUST_SRC)


def fresh_blood(run_dir: Path):
    proj = run_dir / "proj"
    proj.mkdir(parents=True)
    (proj / "main.blood").write_text(BLOOD_SRC)
    (proj / "package.blood").write_text(BLOOD_PKG)
    (run_dir / "out").mkdir()


def modify_rust(run_dir: Path):
    p = run_dir / "src/main.rs"
    s = p.read_text()
    assert RUST_OLD in s
    p.write_text(s.replace(RUST_OLD, RUST_NEW))


def modify_blood(run_dir: Path):
    p = run_dir / "main.blood"
    s = p.read_text()
    assert BLOOD_OLD in s
    p.write_text(s.replace(BLOOD_OLD, BLOOD_NEW))


def run_cmd(cmd, cwd: Path, env=None):
    t0 = time.perf_counter()
    p = subprocess.run(cmd, cwd=cwd, env=env or ENV_BASE,
                       stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    dt = time.perf_counter() - t0
    out = p.stdout.strip()
    return {"sec": dt, "rc": p.returncode,
            "tail": "\n".join(out.splitlines()[-3:])}


def dir_stats(path: Path):
    if not path.exists():
        return {"exists": False, "bytes": 0, "files": 0, "ext": {}}
    total = 0
    files = 0
    ext = {}
    for base, _dirs, names in os.walk(path):
        for n in names:
            fp = os.path.join(base, n)
            try:
                sz = os.path.getsize(fp)
            except OSError:
                continue
            total += sz
            files += 1
            e = os.path.splitext(n)[1] or "(noext)"
            ext[e] = ext.get(e, 0) + 1
    return {"exists": True, "bytes": total, "files": files,
            "ext": dict(sorted(ext.items(), key=lambda kv: -kv[1]))}


def file_size(path: Path):
    return path.stat().st_size if path.exists() else None


def run_rust_scenario(kind: str, rep: int):
    run_dir = WORK / "rust" / kind / str(rep)
    fresh_rust(run_dir)
    proj = run_dir / "proj"
    rec = {}
    if kind == "check":
        rec["cold_check"] = run_cmd(["cargo", "check"], proj)
        rec["warm_check"] = run_cmd(["cargo", "check"], proj)
        modify_rust(proj)
        rec["mod_check"] = run_cmd(["cargo", "check"], proj)
        rec["artifacts"] = dir_stats(proj / "target")
    elif kind == "build":
        rec["cold_build"] = run_cmd(["cargo", "build"], proj)
        rec["run_before"] = run_cmd([str(proj / "target/debug/rust_demo")], proj)
        rec["warm_build"] = run_cmd(["cargo", "build"], proj)
        rec["artifacts_after_cold"] = dir_stats(proj / "target")
        rec["incremental_after_cold"] = dir_stats(proj / "target/debug/incremental")
        modify_rust(proj)
        rec["mod_build"] = run_cmd(["cargo", "build"], proj)
        rec["run_after"] = run_cmd([str(proj / "target/debug/rust_demo")], proj)
        rec["artifacts_after_mod"] = dir_stats(proj / "target")
        rec["incremental_after_mod"] = dir_stats(proj / "target/debug/incremental")
        rec["binary_dev"] = file_size(proj / "target/debug/rust_demo")
    elif kind == "release":
        rec["cold_build"] = run_cmd(["cargo", "build", "--release"], proj)
        rec["warm_build"] = run_cmd(["cargo", "build", "--release"], proj)
        rec["run_before"] = run_cmd([str(proj / "target/release/rust_demo")], proj)
        modify_rust(proj)
        rec["mod_build"] = run_cmd(["cargo", "build", "--release"], proj)
        rec["run_after"] = run_cmd([str(proj / "target/release/rust_demo")], proj)
        rec["artifacts_after_mod"] = dir_stats(proj / "target")
        rec["binary_rel"] = file_size(proj / "target/release/rust_demo")
    elif kind == "test":
        rec["cold_test"] = run_cmd(["cargo", "test"], proj)
        rec["artifacts"] = dir_stats(proj / "target")
    return rec


def blood_env(run_dir: Path):
    env = dict(ENV_BASE)
    env["XDG_CACHE_HOME"] = str(run_dir / "xdg-cache")
    return env


def blood_cmd(run_dir: Path, *args):
    return ["blood", "--db", str(run_dir / "db-store"), *args]


def run_blood_scenario(kind: str, rep: int):
    run_dir = WORK / "blood" / kind / str(rep)
    fresh_blood(run_dir)
    proj = run_dir / "proj"
    env = blood_env(run_dir)
    out_dev = run_dir / "out/blood_demo"
    out_rel = run_dir / "out/blood_demo_release"
    rec = {}
    if kind == "check":
        rec["cold_check"] = run_cmd(blood_cmd(run_dir, "check"), proj, env)
        rec["warm_check"] = run_cmd(blood_cmd(run_dir, "check"), proj, env)
        modify_blood(proj)
        rec["mod_check"] = run_cmd(blood_cmd(run_dir, "check"), proj, env)
        rec["db_store"] = dir_stats(run_dir / "db-store")
        rec["xdg_cache"] = dir_stats(run_dir / "xdg-cache")
    elif kind == "build":
        rec["cold_build"] = run_cmd(blood_cmd(run_dir, "build", "--dev", "-o", str(out_dev)), proj, env)
        rec["run_before"] = run_cmd([str(out_dev)], proj, env)
        rec["warm_build"] = run_cmd(blood_cmd(run_dir, "build", "--dev", "-o", str(out_dev)), proj, env)
        rec["db_after_cold"] = dir_stats(run_dir / "db-store")
        rec["xdg_after_cold"] = dir_stats(run_dir / "xdg-cache")
        modify_blood(proj)
        rec["mod_build"] = run_cmd(blood_cmd(run_dir, "build", "--dev", "-o", str(out_dev)), proj, env)
        rec["run_after"] = run_cmd([str(out_dev)], proj, env)
        rec["db_after_mod"] = dir_stats(run_dir / "db-store")
        rec["xdg_after_mod"] = dir_stats(run_dir / "xdg-cache")
        rec["binary_dev"] = file_size(out_dev)
    elif kind == "release":
        rec["cold_build"] = run_cmd(blood_cmd(run_dir, "build", "--release", "-o", str(out_rel)), proj, env)
        rec["warm_build"] = run_cmd(blood_cmd(run_dir, "build", "--release", "-o", str(out_rel)), proj, env)
        rec["run_before"] = run_cmd([str(out_rel)], proj, env)
        modify_blood(proj)
        rec["mod_build"] = run_cmd(blood_cmd(run_dir, "build", "--release", "-o", str(out_rel)), proj, env)
        rec["run_after"] = run_cmd([str(out_rel)], proj, env)
        rec["db_after_mod"] = dir_stats(run_dir / "db-store")
        rec["xdg_after_mod"] = dir_stats(run_dir / "xdg-cache")
        rec["binary_rel"] = file_size(out_rel)
    elif kind == "test":
        rec["cold_test"] = run_cmd(blood_cmd(run_dir, "test"), proj, env)
        rec["db_store"] = dir_stats(run_dir / "db-store")
    return rec


def main():
    WORK.mkdir(parents=True, exist_ok=True)
    results = {"rust": {}, "blood": {}}
    for lang, fn, kinds in (("rust", run_rust_scenario, ["check", "build", "release", "test"]),
                            ("blood", run_blood_scenario, ["check", "build", "release", "test"])):
        for kind in kinds:
            runs = []
            for rep in range(1, REPS + 1):
                rec = fn(kind, rep)
                runs.append(rec)
                times = {k: round(v["sec"], 3) for k, v in rec.items()
                         if isinstance(v, dict) and "sec" in v}
                print(f"{lang:5s} {kind:7s} rep{rep}: {times}", flush=True)
            results[lang][kind] = runs

    out = ROOT / "results.json"
    out.write_text(json.dumps(results, indent=2, ensure_ascii=False))
    print(f"\nwrote {out}")


if __name__ == "__main__":
    main()
