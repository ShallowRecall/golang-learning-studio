# 第 14 课：并发基石 —— `Goroutine` 与 `Channel`

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比（并发模型核心差异）

| 并发模型维度 | **Go** | **Java** | **Kotlin** | **Python** | **JS (Node/Browser)** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 并发执行单元 | **Goroutine**（当前运行时通常 ~2KB 起始栈，GMP 调度） | `Thread`（~1MB） / 虚拟线程（Java 21+） | `Coroutine`（挂起函数 `suspend`） | `threading`（受 GIL 限制）/ `asyncio` | **单线程事件循环** + Web Worker |
| 多核并行 CPU | **原生多核并行**（`GOMAXPROCS`） | 原生多核并行 | 原生多核并行 | 多线程 CPU 密集型被 GIL 串行化 | 默认单核（需 Worker Threads） |
| 通信协作原语 | **`chan T` 通道 + `select`** | `BlockingQueue` / `CompletableFuture` | **`Channel<T>` / `Flow` + `select`** | `queue.Queue` / `asyncio.Queue` | `Promise.race` / `MessageChannel` |
| 传染性（函数染色） | **无函数染色**（普通函数直接 `go fn()`） | 无染色 | `suspend` 有函数染色 | `async/await` 有函数染色 | `async/await` 有函数染色 |

> **核心优势对比**：在 JS/Python/Kotlin 中，异步函数会“传染”调用链（到处加 `async`/`suspend`）；而在 **Go 中所有函数看起来都是同步写法**，由 Go 运行时在底层 I/O 阻塞时自动挂起切换 Goroutine！

---

## 二、核心知识精讲（数形结合）

### 1. 内存开销对比（为什么 Go 能轻松开 10 万协程？）

```text
传统 OS 线程 (Java 传统 Thread):   [================ ~1 MB 栈内存 ================]  (1万个 ≈ 10 GB)
Go Goroutine (动态伸缩栈):         [ 2KB 起 ]                                       (10万个 ≈ 200 MB)
```

### 2. Go GMP 调度模型简图（M:N 用户态调度）

```mermaid
flowchart TB
    subgraph Goroutines["海量 Goroutine (G: 当前通常 2KB 起始栈)"]
        G1["G1"]
        G2["G2"]
        G3["G3"]
        G4["G4"]
    end
    subgraph Processors["逻辑处理器队列 (P: 默认 GOMAXPROCS)"]
        P1["P1 本地运行队列"]
        P2["P2 本地运行队列"]
    end
    subgraph OS["内核线程 (M: OS Thread)"]
        M1["M1 (由 OS 调度)"]
        M2["M2 (由 OS 调度)"]
    end
    G1 & G2 --> P1 --> M1
    G3 & G4 --> P2 --> M2
```

> 这张图描述的是当前 Go 运行时实现，不是语言规范。M 是 OS 线程，通常不会被绑定到某个 CPU 核；P 的数量默认等于 `GOMAXPROCS`，可以调整。

### 3. 无缓冲 vs 有缓冲 Channel 阻塞图解

![无缓冲死等握手 vs 有缓冲放完就走与发送方 close](../../assets/golang-learning-illustrations/05-goroutine-channel-sync.png)

```text
1) 无缓冲 unbuf := make(chan string)  [同步握手，容量=0]
   Sender: ──► unbuf <- msg ══(阻塞等待直到有人接收)══► 双方交接成功 ──► 继续
   Receiver:                      ▲
                             <-unbuf

2) 有缓冲 buf := make(chan int, 2)     [解耦队列，容量=2]
   Sender: ──► 放入[10] (不阻塞) ──► 放入[20] (不阻塞) ──► 放入[30] (满! 阻塞)
   Buffer:     [ 10 | __ ]           [ 10 | 20 ]
```

### 4. Channel 操作行为速查表

| 操作 | `nil` Channel | 打开的 Channel | 已关闭的 Channel |
| :--- | :--- | :--- | :--- |
| 发送 `ch <- x` | 永久阻塞 | 缓冲未满写入 / 满则阻塞 | **触发 panic** |
| 接收 `<-ch` | 永久阻塞 | 有数据读出 / 空则阻塞 | 读完残余后立即返回 `(零值, false)` |
| `close(ch)` | **触发 panic** | 正常关闭 | **触发 panic** |

---

## 三、动手运行与小练习

```bash
go run ./lessons/14_goroutines_and_channels
```

**课后练习：**
1. 实现一个简单并发 Worker Pool（工作池）：启动 3 个 Worker 协程从 `jobs` channel 领任务并把结果写入 `results` channel，全部完成后安全关闭并汇总输出。

---

上一课：[第 13 课](../13_packages_and_visibility/README.md) | 下一课：[第 15 课：并发安全与 Context](../15_sync_and_context/README.md)
