# 第 15 课：并发安全（`sync`）与上下文控制（`context`）

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 同步与取消机制 | **Go** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 互斥锁 | `sync.Mutex` + `defer Unlock()` | `synchronized` / `ReentrantLock` | `Mutex.withLock {}`（协程锁） | `threading.Lock()`（`with lock:`） | 单线程无共享内存锁需求 |
| 原子计数 | `sync/atomic`（`atomic.Int64`） | `AtomicLong` | `AtomicLong` / `kotlinx.atomicfu` | 无内置原子整数（靠 GIL/锁） | `Atomics`（`SharedArrayBuffer`） |
| 并发单例初始化 | `sync.Once` | 双重检查锁定 / 静态内部类 | `by lazy {}`（默认线程安全） | 模块导入锁 / 手写锁 | ESM 模块加载天然单次执行 |
| 超时与任务取消传播 | **`context.Context` 树形取消** | `Future.cancel` / `StructuredTaskScope` | **结构化并发 `Job` / `withTimeout`** | `asyncio.wait_for` / `TaskGroup` | **`AbortController` / `AbortSignal`** |
| 竞态检测器 | **内置 `go run -race`** | 需借助第三方工具（如 JCStress） | 同 JVM | 无原生内置检测器 | 无 |

---

## 二、核心知识精讲（数形结合）

### 1. 数据竞争（Data Race）数字错乱示意图

为什么 50 个协程各累加 100 次（理论 `5000`），不加锁往往只得到 `3742`？

```text
假设当前 count = 100:
  Goroutine A: 读 count(100) ────────► 计算 100+1=101 ──► 写入 101
  Goroutine B:       读 count(100) ────────► 计算 100+1=101 ──► 写入 101 (覆盖了 A!)

结果: 2 次累加只生效了 1 次 (5000 次写入丢失了大量更新)!
解法: sync.Mutex (串行进入临界区) 或 atomic.Int64 (CPU 硬件 CAS 原子指令) ──► 精确等于 5000!
```

### 2. `context.Context` 树形级联取消模型

就像 JS 的 `AbortController` 或 Kotlin 的父子协程 `Job` 树，父 Context 一旦取消/超时，**整棵子树瞬间全部收到信号**：

![超时/cancel 一拉全停 vs 子断不伤父](../../assets/golang-learning-illustrations/08-context-cancel-tree.png)

```mermaid
flowchart TD
    Root["context.Background() 根上下文"] --> ReqCtx["WithTimeout(100ms)\n收到请求时创建"]
    ReqCtx --> W1["Worker A (监听 ctx.Done)"]
    ReqCtx --> DB["DB 查询 (传入同一 ctx)"]
    ReqCtx --> RPC["下游 RPC 调用 (派生更短超时)"]
    Timeout["100ms 到期 或 调用 cancel()"] -.->|"关闭 ctx.Done() 广播频道"| ReqCtx
```

### 3. 同步原语性能与场景对比

| 工具 | 适用场景 | 核心避坑点 |
| :--- | :--- | :--- |
| `atomic.Int64` | 简单计数器、状态开关 | 不适合保护多个关联字段 |
| `sync.Mutex` | 临界区代码、多字段一致修改 | 含锁的结构体**严禁值拷贝**（必传指针） |
| `sync.RWMutex` | 明显读多写少（如本地缓存） | 写锁未释放前新读锁会阻塞 |
| `sync.Once` | 全局配置、连接池单次初始化 | 初始化函数若 panic 也算已执行 1 次 |

---

## 三、动手运行与小练习

```bash
# 强烈建议加上 -race 开启 Go 内置竞态检测器！
go run -race ./lessons/15_sync_and_context

# 若本机 CGO_ENABLED=0 或没有 C 编译器，先用普通模式理解示例
go run ./lessons/15_sync_and_context
```

> `-race` 依赖 CGO 和 C 编译器。准备好工具链后再启用；没有时不要把普通运行结果当成竞态检测结果。

**课后练习：**
1. 在 `demoMutex()` 中暂时去掉 `c.mu.Lock()` 和 `Unlock()`，然后运行 `go run -race ./lessons/15_sync_and_context`，亲眼看一次 `WARNING: DATA RACE` 的检测报告，再恢复锁代码。

---

上一课：[第 14 课](../14_goroutines_and_channels/README.md) | 下一课：[第 16 课：高频标准库与工程测试](../16_testing_and_stdlib/README.md)
