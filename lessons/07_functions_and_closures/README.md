# 第 07 课：函数、多返回值、可变参数与闭包

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 函数特性 | **Go** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 多返回值 | **原生支持 `(res, err)`** | 不支持（需包装 DTO/`Record`） | 解构 `Pair`/`Triple`/`data class` | 原生元组 `return a, b` | 返回数组/对象解构 `[a, b]` |
| 默认参数 / 命名传参 | ❌ 不支持（用 Config 结构体或 Options） | ❌ 不支持（靠方法重载） | ✅ 原生支持 | ✅ 原生支持 `def f(a=1)` | ✅ 默认参数 `function f(a = 1)` |
| 可变参数 | `nums ...int`（展开 `s...`） | `int... nums` | `vararg nums: Int`（展开 `*arr`） | `*args` / `**kwargs` | `...args`（剩余/展开运算符） |
| 函数作为一等公民 | ✅ 一等公民 + `type Fn func(...)` | Lambda + `@FunctionalInterface` | ✅ 一等公民 + 函数类型 `(Int) -> Int` | ✅ 一等公民 | ✅ 一等公民 |
| 闭包捕获循环变量 | **Go 1.22+ 每次迭代独立变量** | 要求变量 `effectively final` | 自由捕获可修改外部 `var` | **经典晚绑定坑**（需 `lambda x=i:`） | `let` 块作用域安全；`var` 会共享 |

---

## 二、核心知识精讲（数形结合）

### 1. 闭包（Closure）内存绑定示意图

调用 `c1 := makeCounter(0)` 和 `c2 := makeCounter(100)` 后，两个闭包持有各自独立的堆上环境：

```text
c1 ──► [ 函数指针 + 环境指针 ] ──► 堆上独立变量 count_1 = 0  ──► 调用3次: 1 → 2 → 3
c2 ──► [ 函数指针 + 环境指针 ] ──► 堆上独立变量 count_2 = 100 ──► 调用2次: 101 → 102
```

### 2. Go 1.22+ 循环变量捕获对比（避坑经典）

```text
Go 1.21 及更早 (与 Python lambda / JS var 类似):
  i (同一块内存) ──► 迭代 0, 1, 2 结束时 i=3 ──► 所有闭包读取同一个 i ──► 全打印 3!

Go 1.22+ (与 JS let 块作用域一致):
  iter 0: i_0 = 0 ◄── func[0]  ──► 打印 0
  iter 1: i_1 = 1 ◄── func[1]  ──► 打印 1
  iter 2: i_2 = 2 ◄── func[2]  ──► 打印 2
```

### 3. 可变参数与切片展开关系

- 形参 `nums ...int` 在函数内部**完全等价于 `[]int`**。
- 实参展开：`slice...`（类似 JS `...slice`、Python `*slice`、Kotlin `*arr`）。

---

## 三、动手运行与小练习

```bash
go run ./lessons/07_functions_and_closures
```

**课后练习：**
1. 实现一个高阶过滤函数 `FilterInts(nums []int, predicate func(int) bool) []int`，过滤出所有大于 `10` 的偶数。
2. 写一个带记忆化缓存（Memoization）的闭包函数实现斐波那契数列。

---

上一课：[第 06 课](../06_pointers_and_memory/README.md) | 下一课：[第 08 课：`defer`、`panic` 与 `recover`](../08_defer_panic_recover/README.md)
