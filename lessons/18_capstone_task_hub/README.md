# 第 18 课：综合实战收官项目 —— 并发任务调度 HTTP 网关

对应代码：[main.go](./main.go) · 测试代码：[hub_test.go](./hub_test.go)

> 这是整套课程的**收官工程**：把小接口、哨兵错误链、`RWMutex`、`atomic`、`Worker Pool`、`context.WithTimeout` 与 `net/http` + `httptest` 全部融为一体。

---

## 一、五语言后端微服务架构对照

| 工程能力 | **Go (`TaskHub`)** | **Java (Spring Boot)** | **Kotlin (Ktor)** | **Python (FastAPI)** | **JS (Fastify / Node)** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| HTTP 路由服务 | **标准库 `net/http` 零依赖** | Spring Web / Tomcat | Ktor + Netty | FastAPI + Uvicorn | Express / Fastify |
| 有界并发池 | `make(chan job, N)` + `wg.Go` | `ThreadPoolExecutor` | `CoroutineDispatcher.limitedParallelism` | `asyncio.Semaphore` | `p-limit` / Promise 队列 |
| 请求级超时 | `context.WithTimeout` 透传 | Servlet Async / WebClient timeout | `withTimeout(ms) {}` | `asyncio.timeout(s)` | `AbortSignal.timeout(ms)` |
| 端到端单测 | **内置 `httptest.NewRecorder`** | `MockMvc` / Testcontainers | `testApplication {}` | `TestClient` | `supertest` / `app.inject()` |

---

## 二、网关内部数据流（数形结合）

```mermaid
flowchart LR
    HTTP["POST /tasks (带 WithTimeout)"] -->|"入队 (有界缓冲 queue)"| Pool["Worker Pool (N 个固定协程)"]
    Pool -->|"调用小接口"| Runner["JobRunner.Run(ctx, payload)"]
    Runner -->|"写状态"| Store["sync.RWMutex + map"]
    Runner -->|"通知完成"| HTTP
    Timeout["超时到期 -> 触发 ctx.Done()"] -.->|"返回 HTTP 504"| HTTP
```

---

## 三、需求与接口契约

| 接口 | 成功行为 | 失败行为 |
| :--- | :--- | :--- |
| `POST /tasks` | 入队并等待任务完成，返回 `TaskRecord` | 空 payload 返回 400；超时返回 504；网关关闭返回 503 |
| `GET /tasks?id=任务ID` | 返回已保存的任务记录 | 未找到返回 404 |
| `GET /health` | 返回 `status` 与已完成任务数 | 无 |

`POST /tasks` 的请求体包含：

- `payload`：必填任务内容。
- `timeoutMs`：可选，单次请求的超时时间。

## 四、验收标准

完成本课后，代码应满足以下条件：

- 任意时刻并行执行的任务数不超过 `workers`。
- 请求超时后，HTTP 返回 504，未完成的任务不再阻塞等待。
- 任务记录由 `RWMutex` 保护，`completed` 由原子变量保护。
- `Close` 只关闭一次，并与并发 `Submit` 安全协作。
- 所有已接收任务完成后，`Close` 才返回。
- 测试覆盖成功、超时、查询和并发关闭。

## 五、实现步骤

1. 定义 `JobRunner` 小接口，隔离真实任务执行。
2. 创建有界 `queue`，启动固定数量的 Worker。
3. Worker 读取任务，调用 `Runner.Run(ctx, payload)`，写入记录并通知请求方。
4. `Submit` 负责入队、等待完成，并响应 `ctx.Done()`；`Close` 与 `Submit` 通过锁协调，避免 `send on closed channel`。
5. `Handler` 负责 JSON 编解码、HTTP 状态码和错误映射。
6. 用 `httptest` 做无端口测试，再补并发关闭测试。

## 六、动手运行与扩展

```bash
go run -race ./lessons/18_capstone_task_hub
go test -v -race ./lessons/18_capstone_task_hub

# 没有 CGO/C 编译器时先运行普通版本
go run ./lessons/18_capstone_task_hub
go test -v ./lessons/18_capstone_task_hub
```

> `-race` 依赖 CGO 和 C 编译器。没有工具链时，普通测试仍然可以验证功能逻辑，但不能替代竞态检测。

**收官思考与扩展：**
1. 在 `Handler()` 里增加 `GET /tasks/all`，使用 `maps.Keys` + `slices.Sorted` 按任务 ID 升序返回全部任务列表。
2. 完成配套练习 `exercises/18_capstone`：实现支持顺序保真、Worker 并发控制和 `Context` 快速失败取消的 `BatchExecute`。
3. 增加请求体大小限制、HTTP 服务超时和优雅关闭，比较教学实现与生产实现的差距。

---

上一课：[第 17 课：Go 1.23~1.27 现代新特性](../17_modern_go_features/README.md)
