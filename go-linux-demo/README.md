# go-linux-demo

- **动手体验：在 Go 程序中启动 Linux**
  - 第一个 Linux Machine（`basic/`）
  - 运行一个真正的 OCI 容器（`redis/`）
  - 把容器嵌入 Go 二进制（`embed/`）
- **go-linux 不只是一个 Linux 启动器**
  - 在 Go 进程中提供 Docker Engine API（`engineapi/`、`dockerd/`）
  - Go 函数直接成为 Linux 进程（`programs/`）
  - 快照与恢复（`snapshot/`）
  - 使用 testcontainers-go 的集成测试（`testcontainers/`）

## 环境

| 项目 | 实测环境 |
| --- | --- |
| 主机 | Linux 7.0.0，linux/amd64，4 vCPU，8 GiB 内存 |
| Go | go1.27.3（go-linux 要求 1.25.12+） |
| go-linux | v0.1.1 |
| linuxwasm2go | v0.1.0 |
| Docker CLI | 29.8.0（仅 `dockerd/` 示例使用；**没有 Docker Daemon**） |
| testcontainers-go | v0.45.0 |

## 目录

```
go-linux-demo/
├── basic/             # 第一个 Linux Machine：linux.New + vm.Exec
├── redis/             # oci.Pull + Entrypoint + WaitFor + Publish（额外 PING 验证）
├── embed/             # //go:embed alpine.img + oci.Read；含生成的 alpine.img
├── programs/          # linux.Program：Go 函数作为 Guest 的 /usr/bin/upper
├── snapshot/          # Snapshot / WriteTo / ReadSnapshot / Restore（文章未给代码）
├── engineapi/         # 文章 TestMain 片段 + Docker Engine API 测试
├── dockerd/           # golinux dockerd + docker CLI 完整脚本
├── testcontainers/    # 独立模块：testcontainers-go 运行 Redis 的测试
├── build.sh           # 按小内存机器所需参数构建全部示例
└── README.md
```

## 构建

首次构建需要编译 wasm2go 生成的 Linux 内核（7 个包，约 480 MB Go 源码）。在本机（9 GiB 内存）如果并行编译，Go 编译器会因内存不足被杀掉；需要串行并限制内存：

```bash
./build.sh
```

`build.sh` 实际使用的参数是：

```bash
GOMAXPROCS=1 GOGC=40 GOMEMLIMIT=2800MiB go build -p 1 ...
```

实测：p0 单包编译 2 分 13 秒，其余部分 6 分 18 秒，编译器峰值 RSS 约 2～3 GB。内核包进入 build cache 后，后续构建只需几秒。

> 注意：`go test` 默认会运行 vet，vet 在本例中会再次扫描巨大的内核包并可能 OOM。运行测试时请加 `-vet=off`。

## 运行与实测结果

### 1. 第一个 Linux Machine（`basic/`）

```bash
go run ./basic        # 或 ./bin/basic
```

实测输出，与文章预期完全一致：

```
Linux aarch64
hello from go-linux
```

进程级计时约 0.11 秒（包含 Go 启动和内核加载）。

### 2. OCI 容器（`redis/`）

```bash
go run ./redis        # 或 ./bin/redis
```

实测输出（首次拉取镜像约 4 秒；镜像缓存后约 1.9 秒）：

```
Redis is ready at 127.0.0.1:38445
PING -> +PONG
```

### 3. 把容器嵌入 Go 二进制（`embed/`）

```bash
go build -o bin/golinux github.com/goccy/go-linux/cmd/golinux
bin/golinux save -o embed/alpine.img alpine:3.22

CGO_ENABLED=0 go build -o bin/embed ./embed
./bin/embed
```

实测：

```
3.22.8
```

- `alpine.img`：8.3 MB（文章 README 示例为 8.6 MB，同一个量级）。
- 静态二进制：93 MB，`file` 显示 `statically linked`，`ldd` 显示“不是动态可执行文件”。
- `CGO_ENABLED=0` 会改变依赖图的构建配置，导致内核包重新编译一次；实测约 2 分钟。

### 4. Docker Engine API（`engineapi/`）

这里是一个通过 Engine API 拉镜像、跑容器、读文件的测试：

```bash
go test -vet=off -v ./engineapi
```

实测：

```
=== RUN   TestDockerEngineAPI
    main_test.go:58: engine API 1.47, Os linux
--- PASS: TestDockerEngineAPI (1.68s)
PASS
```

测试依次调用 `/version`、`/images/create`、`/containers/create`、`/containers/{id}/start`、`/wait`、`/archive`，验证容器写的文件内容为 `hello from the docker engine api`。

### 5. `golinux dockerd` + docker CLI（`dockerd/`）

```bash
GOLINUX=$PWD/bin/golinux ./dockerd/dockerd.sh
```

脚本完整执行文章中的命令。实测（注意没有运行任何 Docker Daemon）：

```
Client: Docker Engine - Community
 Version:           29.8.0
 API version:       1.47 (downgraded from 1.56)

Server:
 Engine:
  Version:          go-linux
  API version:      1.47

== docker run --rm alpine:3.22 echo hello ==
hello

== docker exec cache redis-cli ping ==
PONG

== docker logs cache (tail) ==
... * Ready to accept connections tcp

== docker stop cache && docker rm cache ==
cache
cache
OK
```

docker CLI 会把 API 版本协商到 1.47，随后所有容器都是 `golinux dockerd` 进程中的 go-linux Machine。

### 6. Go 函数成为 Linux 进程（`programs/`）

```bash
go run ./programs     # 或 ./bin/programs
```

实测：

```
HELLO
ABC
exit=0
```

Guest 里 `/usr/bin/upper` 是一个普通可执行文件：有 stdin/stdout 管道、能被 shell 调用、退出码正常；Host 上真正执行的是 `Run` 这个 Go 函数。

### 7. 快照与恢复（`snapshot/`）

文章这一节没有给出代码。示例做了以下事情：

1. 在 Guest 写入 `/tmp/state.txt`；
2. 启动一个每 50ms 自增的后台计数进程；
3. `vm.Snapshot` 保存整台 Machine；
4. `WriteTo` 写入文件，`ReadSnapshot` 读回；
5. `linux.Restore` 恢复两次。

```bash
go run ./snapshot     # 或 ./bin/snapshot
```

实测：

```
hello from before the snapshot
snapshot took 14.086922ms (memory 256 MiB)
snapshot file is 15251712 bytes
restore took 15.921707ms
after restore: hello from before the snapshot
counter: before snapshot=7, after restore=8, 300ms later=13
second restore: hello from before the snapshot
```

文件和**后台进程**都被保存并继续运行（计数器 7 → 8 → 13）。go-linux项目readme中提到在 Apple M5 上给出的恢复时间是 2～3ms；本机是 amd64 宿主上的 arm64 模拟执行，多次实测快照约 14～15ms、恢复约 16～22ms，属于同一数量级。

### 8. testcontainers-go（`testcontainers/`）

这里用真实的 testcontainers-go v0.45.0 验证：

```bash
cd testcontainers
go test -vet=off -v .
```

实测：

```
Connected to docker:
  Server Version: go-linux
  API Version: 1.47
...
🐳 Creating container for image redis:7-alpine
✅ Container started: ced8c0243da2
⏳ Waiting for: all of: [port 6379/tcp to be listening, log message "* Ready to accept connections"]
🔔 Container is ready: ced8c0243da2
    redis_test.go:61: redis container endpoint: 127.0.0.1:41905
    redis_test.go:81: PING -> +PONG
--- PASS: TestRedisWithTestcontainers (0.95s)
```

`TESTCONTAINERS_RYUK_DISABLED=true` 是必要的：Ryuk 清理容器需要宿主机 Docker socket，而这里根本没有 Docker Daemon。

## 一键运行

```bash
./build.sh                      # 构建所有示例（首次较慢）

./bin/basic
./bin/redis
./bin/embed
./bin/programs
./bin/snapshot

GOLINUX=$PWD/bin/golinux ./dockerd/dockerd.sh

go test -vet=off -v ./engineapi
(cd testcontainers && go test -vet=off -v .)
```
