# 第 06 课：指针（`Pointer`）与 Go 的内存传递语义

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 内存与传参特性 | **Go** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 显式指针 `*T` / `&x` | ✅ 有（但禁止指针算术 `p++`） | ❌ 无（所有对象本质隐式引用） | ❌ 无 | ❌ 无 | ❌ 无 |
| 基础类型 vs 结构体内存 | 结构体可紧贴放**栈上连续内存** | 对象几乎都在**堆上**（仅引用在栈） | 同 JVM（除内联 `value class`） | 万物皆堆对象（甚至 `int` 也是对象） | 对象都在堆，基础值由引擎优化 |
| 函数传参机制 | **严格值传递**（传 `*T` 是拷贝 8B 地址值） | **值传递**（基本类型传值，对象传引用拷贝） | 同 Java | **传对象引用**（Call by Object Reference） | **传值 / 传引用拷贝** |
| 可空指针安全 | 需手动 `if p != nil` | 易触发 `NullPointerException` | **编译期空安全 `T?`** | `None` 判断 | `?.` 可选链避 `TypeError` |

---

## 二、核心知识精讲（数形结合）

### 1. 值传参 vs 指针传参内存变化图

```text
调用前:  main 栈帧中 c = Counter{Value: 1}  (假设地址 0x1000)

方案 A: incrementByValue(c) —— 拷贝整个结构体副本
  main 栈帧 [0x1000]: Value = 1
  func 栈帧 [0x2000]: Value = 1  ──► 自增后变成 2 (函数结束即销毁，0x1000 仍为 1!)

方案 B: incrementByPointer(&c) —— 仅拷贝 8 字节指针地址
  main 栈帧 [0x1000]: Value = 1
                         ▲
  func 栈帧 [0x2000]: ptr = 0x1000 ──► *ptr 自增，直接把 0x1000 改为 2!
```

### 2. 逃逸分析（Escape Analysis）决策流

为什么 Go 函数返回局部变量的 `&c` 不会像 C 语言那样产生“悬空指针”？

![栈上回收 vs return &c 逃逸到堆](../../assets/golang-learning-illustrations/06-pointer-stack-escape.png)

```mermaid
flowchart TD
    Alloc["函数内声明变量 c := Counter{...}"] --> Check{"编译器逃逸分析: &c 是否被返回或被外部引用?"}
    Check -->|否: 仅函数内部使用| Stack["分配在栈 Stack (随栈帧自动极速回收, 0 GC 压力)"]
    Check -->|是: 逃逸到函数外部| Heap["自动分配在堆 Heap (由 Go GC 负责生命周期)"]
```

### 3. 传值 vs 传指针选型参考

| 情况 | 建议传指针 `*T` | 建议直接传值 `T` |
| :--- | :---: | :---: |
| 需要修改调用方原对象字段 | ✅ | |
| 结构体很大（如上百字节配置） | ✅ | |
| 表达字段“可选 / 缺失”（如 JSON `*int`） | ✅ | |
| 基础类型（`int`/`string`/`bool`） | | ✅ |
| `slice` / `map` / `channel` | | ✅（它们描述符内部已带指针） |

---

## 三、动手运行与小练习

```bash
go run ./lessons/06_pointers_and_memory
```

**课后练习：**
1. 写一个 `swap(a, b *int)` 函数，原地交换两个 `int` 变量的值。
2. 尝试在终端运行 `go build -gcflags="-m" ./lessons/06_pointers_and_memory`，观察编译器打印的逃逸分析日志（`moved to heap: c`）。

---

上一课：[第 05 课](../05_maps_and_sets/README.md) | 下一课：[第 07 课：函数与闭包](../07_functions_and_closures/README.md)
