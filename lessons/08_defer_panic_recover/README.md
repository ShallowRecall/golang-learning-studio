# 第 08 课：延迟执行（`defer`）与异常恢复（`panic` / `recover`）

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 清理与异常机制 | **Go** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 资源自动清理 | **`defer f.Close()`**（任意语句成对紧跟） | `try (var f = ...)` / `finally` | `f.use { ... }` | `with open(...) as f:` | `try { ... } finally {}` / `using` |
| 清理顺序 | 多个 `defer` **LIFO 栈式逆序** | 按 `try()` 声明逆序关闭 | 按嵌套层级退出 | 按 `with` 逆序退出 | 按 `finally` 嵌套退出 |
| 严重异常抛出 | `panic("...")` | `throw new RuntimeException()` | `throw RuntimeException()` | `raise Exception()` | `throw new Error()` |
| 异常兜底捕获 | `defer` 内直接调 `recover()` | `catch (Exception e)` | `catch (e: Exception)` | `except Exception:` | `catch (e)` |
| 常规业务错误 | **不用 panic，返回 `error`** | 抛异常或返回 Result | 抛异常或 `Result<T>` | 抛异常 | 抛异常 / Promise reject |

---

## 二、核心知识精讲（数形结合）

### 1. `defer` 栈（LIFO）与 `return` 拆解时序图

![defer 后进先出与注册时参数求值隐喻图](../../assets/golang-learning-illustrations/03-defer-lifo-stack.png)

```text
注册阶段 (压栈):                  返回前执行 (弹栈 LIFO):
  defer fmt.Println("第1个")  ──►  最后执行: "第1个"
  defer fmt.Println("第2个")  ──►  中间执行: "第2个"
  defer fmt.Println("第3个")  ──►  最先执行: "第3个"
```

```mermaid
flowchart LR
    A["1. 执行函数体"] --> B["2. 写入返回值槽位"]
    B --> C["3. 按 LIFO 逆序执行所有 defer"]
    C --> D["4. 函数真正返回"]
```

### 2. 参数求值时机：为什么直接传参 vs 闭包结果不同？

```text
x := 1
defer fmt.Println(x)          ──► [注册时刻] 立刻拷贝 x=1 进栈! (打印 1)
defer func(){ Println(x) }()  ──► [注册时刻] 只存指针/引用; [执行时刻] x 已变成 99 (打印 99)
x = 99
```

### 3. 匿名返回值 vs 命名返回值对比

| 写法 | 返回步骤拆解 | `defer` 能否改写最终返回值？ |
| :--- | :--- | :---: |
| `func f() int` | 返回槽位 `ret = x` → 执行 `defer`（只改局部 `x`）→ 返回 `ret` | ❌ 不能（输出 `10`） |
| `func f() (res int)` | 已经绑定 `res` → 执行 `defer`（直接改 `res`）→ 返回 `res` | ✅ 可以（输出 `11`） |

---

## 三、动手运行与小练习

```bash
go run ./lessons/08_defer_panic_recover
```

**课后练习：**
1. 写一个计时装饰器函数 `trackTime(name string) func()`，配合 `defer trackTime("查询任务")()` 在函数入口打印开始、退出时自动打印耗时（提示：`defer` 注册的是外层返回的闭包函数）。

---

上一课：[第 07 课](../07_functions_and_closures/README.md) | 下一课：[第 09 课：错误处理哲学](../09_error_handling/README.md)
