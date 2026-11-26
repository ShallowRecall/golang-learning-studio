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

## 三、动手运行与收官挑战

```bash
go run -race ./lessons/18_capstone_task_hub
go test -v -race ./lessons/18_capstone_task_hub
```

**收官思考与扩展：**
1. 试着在 `Handler()` 里增加一个 `GET /tasks/all` 路由，使用第 17 课学到的 `maps.Keys` + `slices.Sorted` 按任务 ID 升序返回全部任务列表。
2. 完成配套压轴练习 `exercises/18_capstone`：亲手实现一个支持顺序保真、Worker 并发控制和 `Context` 快速失败取消的 `BatchExecute` 函数！

---

上一课：[第 17 课：Go 1.23~1.27 现代新特性](../17_modern_go_features/README.md)
