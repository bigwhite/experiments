# go2lean-demo

配套文章：[AI 写的 Go 代码怎么证明正确？土豆姐搬出 Lean 4](https://tonybai.com/2026/mm/dd/go-formal-verification-with-lean4)

这个仓库用两个完整的 Go package 演示 [go2lean](https://github.com/kitproj/go2lean) 的形式化验证流程：

- `isqrt`：整数平方根。默认生成的证明即可完成契约验证。
- `port`：Kit 中 `Port.Unstring` 的修复版本。契约覆盖错误返回值、端口值和溢出边界；`Port.Unstring` 的证明需要手写。
- `testdata/portold`：修复前的 `Port.Unstring`，保留原 Bug，用来复现 Lean 证明失败。`testdata` 目录不会被 `go tool go2lean check ./...` 或 `go test ./...` 匹配。

## 目录结构

```text
.
├── go.mod
├── isqrt/
│   ├── isqrt.go
│   └── isqrt_test.go
├── port/
│   ├── port.go
│   └── port_test.go
├── testdata/portold/
│   └── port.go
├── scripts/
│   └── repro-old-bug.sh
└── lean/                  # go2lean init 生成
    ├── lean-toolchain     # Lean 4.36.0
    ├── lakefile.toml
    ├── Verify.lean
    ├── Verify/Gen/        # go2lean 生成的模型
    └── Verify/Proofs/     # 证明（Port.lean 为手写证明）
```

## 环境要求

- Go 1.24 或更高版本（`go get -tool` 需要）。
- `elan` 和 Lean 4.36.0。`go2lean init` 会把版本写入 `lean/lean-toolchain`，首次 `lake build` 时由 `elan` 自动下载。

安装 `elan`（官方脚本）：

```sh
curl -sSfL https://elan.lean-lang.org/elan-init.sh | sh -s -- -y --default-toolchain none
export PATH="$HOME/.elan/bin:$PATH"
```

Lean 4.36.0 工具链较大（约 650 MB），首次构建需要下载。CI 中建议缓存 `~/.elan/toolchains` 和 `lean/.lake`。

## 安装 go2lean

```sh
go get -tool github.com/kitproj/go2lean/cmd/go2lean@main
go tool go2lean version
```

说明：`Port.Unstring` 的契约用到 `decimal(s)` 和 `strings.Split` 的模型。本文验证时这些能力在 go2lean `main` 分支；`v0.4.0` 还没有 `decimal`。如果只用 `isqrt`，可以改用 `@latest`。

使用 `@main` 时，`go2lean init` 会把 Go 的伪版本写进 `lean/lakefile.toml` 的 `rev`，Lake 无法解析伪版本。需要把它改成对应的提交哈希（或 `main`）：

```toml
[[require]]
name = "go2lean"
git = "https://github.com/kitproj/go2lean"
rev = "fbb9ea7d85a3c61709e7a5ac18804e71e51b7677"
subDir = "lean"
```

## 验证

```sh
go tool go2lean init       # 只需执行一次
go test ./...
go tool go2lean check ./...
```

`check ./...` 会为每个带 `//lean:` 契约的 package 生成 Lean 模型和证明骨架，然后构建 Lean 项目并做公理检查。本仓库的实际输出：

```text
Build completed successfully (47 jobs).
checked 17 theorems, 0 with sorry or other axioms
checked 3 contracts, 0 without a proof
```

三个契约分别是 `Isqrt`、`Port.Unstring` 和 `Parse`。`Isqrt` 的证明骨架可以直接通过；`Port.Unstring` 的自动证明会卡住，`lean/Verify/Proofs/Port.lean` 中保留了手写证明（改编自 go2lean 仓库的 `examples/port`）。

对比 Go 代码和 Lean 模型：

```sh
go tool go2lean run-diff ./isqrt ./port
```

输出：

```text
./isqrt: 40 calls, 0 with different results
./port: 40 calls, 0 with different results
  skipped Port.Unstring: the test cannot make inputs of its types
```

## 复现旧 Bug

`testdata/portold/port.go` 是修复前的代码：`case 2` 中的 `:=` 重新声明了 `err`，遮蔽了第一次解析的错误。

```sh
./scripts/repro-old-bug.sh
```

脚本会执行 `go tool go2lean check ./testdata/portold`，预期失败，然后自动恢复 `lean/Verify.lean` 并把生成的 Portold 文件移到临时目录。关键输出：

```text
The Go functions with errors:
port.go:37: Port.Unstring: the proof of its contract failed
    Verify/Proofs/Portold.lean:15: maximum recursion depth has been reached
go2lean check: lake build: exit status 1
```

Go 侧的回归测试在 `port/port_test.go`：`TestOldUnstringBreaksContract` 用 `:8080` 和 `70000:80` 两个输入证明旧代码违反契约。

## 手动清理

如果手动运行了 `go tool go2lean check ./testdata/portold`，需要从 `lean/Verify.lean` 删除下面这行，并删除生成的 `Portold` 文件，`check ./...` 才会重新通过：

```text
import Verify.Proofs.Portold
```