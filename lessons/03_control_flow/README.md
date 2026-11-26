# 第 03 课：流程控制（`if` / `for` / `switch`）

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 控制结构 | **Go** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `if` 条件语法 | 无括号：`if x > 0 {`（不支持三元 `?:`） | `if (x > 0) {` + `?:` | `if (x > 0)` 本身是表达式 | `if x > 0:` + `a if c else b` | `if (x > 0) {` + `?:` |
| `if` 带作用域初始化 | `if v, err := f(); err != nil {}` | 无（需在外层定义） | 无（常用 `let` 作用域函数） | 海象运算符 `:=`（3.8+） | 无 |
| 循环关键字 | **只有 `for`**（无 `while`） | `for` / `while` / `do-while` | `for` / `while` / `do-while` | `for` / `while` | `for` / `while` / `do-while` |
| 整数范围循环 | `for i := range 5`（Go 1.22+） | `for (int i=0; i<5; i++)` | `for (i in 0 until 5)` | `for i in range(5):` | `for (let i=0; i<5; i++)` |
| `switch` 默认穿透 | **默认 `break`**（需穿透写 `fallthrough`） | 传统 `case:` 默认穿透，`->` 不穿透 | `when` 不穿透（表达式） | `match-case` 不穿透（3.10+） | 默认穿透（必须手写 `break`） |

---

## 二、核心知识精讲（数形结合）

### 1. `switch` 执行模型对比：Go / Kotlin vs Java / JS

```mermaid
flowchart LR
    subgraph GoKotlin["Go switch / Kotlin when (安全默认退出)"]
        G1["匹配 case 1"] --> G2["执行逻辑"] --> G3["自动退出 switch"]
    end
    subgraph OldSwitch["传统 C / Java / JS switch (易漏 break 穿透)"]
        J1["匹配 case 1"] --> J2["执行逻辑"] --> J3{"写了 break?"}
        J3 -->|否| J4["意外继续执行 case 2!"]
        J3 -->|是| J5["退出"]
    end
```

### 2. `for` 循环的 5 种形态统一视图

```text
Go 唯一循环关键字: for
 ├── 1. for init; cond; post {}     --> 传统三段式计数循环
 ├── 2. for cond {}                 --> 等价其他语言 while(cond)
 ├── 3. for {}                      --> 等价 while(true)，配合 break/return
 ├── 4. for k, v := range coll {}   --> 遍历 slice / array / map / string / chan
 └── 5. for i := range N {}         --> Go 1.22+ 整数迭代 0..N-1（类似 Python range(N)）
```

### 3. `if` 初始化收敛作用域

- 常见写法：`if num, err := strconv.Atoi("42"); err != nil { ... }`
- 与 Python 的 `:=` 相比，Go 把变量 `num` 和 `err` 严格限制在 `if/else` 分支内，分支一结束即失效，防止后续代码误用。

---

## 三、动手运行与小练习

```bash
go run ./lessons/03_control_flow
```

**课后练习：**
1. 用 `for i := range 100` 编写经典的 FizzBuzz（3 的倍数打 Fizz，5 的倍数打 Buzz，15 的倍数打 FizzBuzz），分别用 `if` 和无表达式 `switch {}` 实现一次。

---

上一课：[第 02 课](../02_data_types_and_strings/README.md) | 下一课：[第 04 课：数组与切片](../04_arrays_and_slices/README.md)
