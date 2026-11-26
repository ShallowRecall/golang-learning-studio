# 第 09 课：错误处理哲学（`error` 接口、包装、`Is` / `As` / `Join`）

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 错误处理维度 | **Go** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 错误传递方式 | **显式返回值 `(T, error)`** | `try-catch` + 受检异常 `throws` | `try-catch` / `Result<T>` | `try-except` | `try-catch` / `async-await` |
| 控制流可见性 | **显式扁平**：每处可能失败都肉眼可见 | 隐藏跳转（异常沿调用栈冒泡） | 同 Java（函数式可用 `runCatching`） | 隐藏跳转 | 隐藏跳转 |
| 错误链包装 | `fmt.Errorf("ctx: %w", err)` | `new AppException("ctx", cause)` | `AppException("ctx", cause)` | `raise AppErr() from err` | `new Error("ctx", { cause: err })` |
| 精准类型/值匹配 | `errors.Is` / `errors.As` | `catch (SpecificException e)` | `when (e) { is Specific -> ... }` | `except SpecificError as e:` | `e instanceof CustomError` |
| 多错误聚合 | `errors.Join(e1, e2)` | `e.addSuppressed(...)` | 自定义列表/聚合 | `ExceptionGroup`（3.11+） | `AggregateError` |

---

## 二、核心知识精讲（数形结合）

### 1. 错误链包装（`%w` vs `%v`）穿透原理图

```text
底层 DB:      ErrUserNotFound
                  ▲
                  │  fmt.Errorf("getUserProfile(id=404): %w", err)  [保留 Unwrap() 指针!]
                  │
上层 Service: WrapperError { msg: "getUserProfile(id=404): 用户不存在", inner: ErrUserNotFound }

------------------------------------------------------------------------------------------
判断方式对比:
  err == ErrUserNotFound            ──► false! (外层已变成新包装对象)
  errors.Is(err, ErrUserNotFound)   ──► true!  (顺着 Unwrap() 指针链逐层比对直到命中)
```

- 如果误用了 `%v` 而不是 `%w`，相当于**只复制了文字，没有连接 `inner` 指针**，错误链在此处断裂！

### 2. `errors.Is` vs `errors.As` 决策流

```mermaid
flowchart TD
    Err["拿到 err != nil"] --> Choice{"需要识别什么?"}
    Choice -->|"预定义固定错误值 (如 ErrUserNotFound)"| UseIs["errors.Is(err, ErrUserNotFound)"]
    Choice -->|"提取自定义结构体字段 (如 Field/Code)"| UseAs["var ve *ValidationError\nerrors.As(err, &ve)"]
```

### 3. 与 Java / Python 迁移心智对照

- **Java/Python 习惯**：“正常路径写在一起，最后统一 `catch`”。
- **Go 习惯**（Happy Path 靠左对齐）：遇到 `err != nil` 立刻处理并返回（Early Return），正常主流程始终保持在最左侧低缩进！

---

## 三、动手运行与小练习

```bash
go run ./lessons/09_error_handling
```

**课后练习：**
1. 定义一个自定义错误 `HTTPError{StatusCode int, Msg string}`，实现 `Error() string`，并在多步调用包装后用 `errors.As` 取出 `StatusCode`。

---

上一课：[第 08 课](../08_defer_panic_recover/README.md) | 下一课：[第 10 课：结构体与方法](../10_structs_and_methods/README.md)
