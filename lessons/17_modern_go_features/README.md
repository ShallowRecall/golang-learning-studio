# 第 17 课：Go 1.23 ~ 1.27 现代新特性专题

对应代码：[main.go](./main.go) · 测试代码：[modern_test.go](./modern_test.go)

---

## 一、五语言横向对比

| 现代语言特性 | **Go (1.23 ~ 1.27)** | **Java (21+)** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 懒加载迭代器 | **`iter.Seq[T]` + `range`** | `Stream<T>` | `sequence { yield(...) }` | 生成器 `def gen(): yield` | `function* () { yield }` |
| 并发协程组 | **`wg.Go(func() { ... })`** | `StructuredTaskScope` | `coroutineScope { launch }` | `asyncio.TaskGroup()` | `Promise.all([...])` |
| 根目录受限访问 | **`os.OpenRoot(dir)`**（防 `../` 逃逸） | 需手动 `Path.normalize().startsWith()` | 同 Java | 需手动校验 `Path.resolve()` | 需手动 `path.resolve` 检查 |
| 确定性并发测试 | **`testing/synctest` 虚拟时钟** | 需第三方 MockClock / Awaitility | `runTest`（协程虚拟时钟） | `freezegun` / 手动 mock loop | `jest.useFakeTimers()` |
| 基准测试循环 | **`for b.Loop()`** | JMH `@Benchmark` | `kotlinx-benchmark` | `pytest-benchmark` | `bench()` / `tinybench` |

| 示例特性 | 引入版本 |
| :--- | :--- |
| `iter.Seq` / `unique.Make` | Go 1.23 |
| `os.OpenRoot` / `b.Loop()` | Go 1.24 |
| `sync.WaitGroup.Go` / `testing/synctest` | Go 1.25 |

> 本课示例覆盖 Go 1.23~1.25 的代表特性；1.26/1.27 内容需要后续单独补充。`os.OpenRoot` 只约束路径访问，不是完整的进程、网络或内存沙盒。

---

## 二、核心知识精讲（数形结合）

### 1. `iter.Seq` 推拉配合与提前 `break` 机制

```text
调用方 (for v := range Fibonacci)       生产者 (yield func(int) bool)
  │                                       │
  ├── 需要下一个元素 ────────────────────► │ 生成 a, 调用 yield(a)
  │ ◄── 收到 a ─────────────────────────── │
  │                                       │
  └── 遇到 break! ─── yield 返回 false ──► │ 收到 false，立即 return 退出循环!
```

### 2. `os.Root` 路径安全边界与 `synctest` 虚拟时钟气泡

```mermaid
flowchart LR
    Req["用户输入路径: ../secret.txt"] --> Root{"os.OpenRoot('./public')"}
    Root -->|"合法子路径 hello.txt"| Allow["正常读取文件"]
    Root -->|"尝试 ../ 或绝对符号链接逃逸"| Block["直接报错拒绝: path escapes from parent"]
```

```mermaid
flowchart TB
    Bubble["synctest.Test 虚拟气泡 (初始时间 t=0)"] --> Go1["启动超时 5s 的协程并阻塞"]
    Go1 --> Sleep["调用 time.Sleep(5s) 瞬间快进虚拟时钟"]
    Sleep --> Done["0 毫秒真实耗时完成 5s 超时单测!"]
```

---

## 三、动手运行与小练习

```bash
go run ./lessons/17_modern_go_features
go test -v ./lessons/17_modern_go_features
```

**课后练习：**
1. 打开 [modern_test.go](./modern_test.go)，注意看 `TestTimeoutWithSynctest` 虽然测试了 **5 秒超时**，但 `go test -v` 几乎 **0.00s** 完成。
2. 完成配套练习 `exercises/17_modern_go`，实现自己的泛型过滤迭代器 `FilterSeq` 与 `os.OpenRoot` 安全文件读取。

---

上一课：[第 16 课：高频标准库与工程测试](../16_testing_and_stdlib/README.md) | 下一课：[第 18 课：综合实战收官项目](../18_capstone_task_hub/README.md)
