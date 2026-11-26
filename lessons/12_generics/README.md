# 第 12 课：泛型（`Generics`）—— 类型安全的代码复用

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 泛型机制 | **Go (1.18+)** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 语法形式 | `func Sum[T Number](s []T)` | `<T extends Number> T sum(...)` | `fun <T : Number> sum(...)` | `def sum[T: float](s: list[T])`（3.12+） | 无（动态语言天然多态；TS 有 `<T>`） |
| 类型实现策略 | **GC Shape Stenciling**（按内存形状生成特化代码） | **类型擦除**（运行期变 `Object`，基本类型需装箱） | 类型擦除（`inline + reified` 可保留） | 仅类型提示，运行期无检查 | 无 |
| 基本类型性能 | **原生值存储 `[]int` 无装箱开销** | `List<Integer>` 必须装箱，开销大 | 同 JVM | 全是堆对象 | V8 引擎动态特化 |
| 类型约束写法 | 接口联合 `~int \| ~float64`、`comparable` | `T extends Comparable<T>` | `where T : Comparable<T>` | `TypeVar` / `Protocol` | TS `extends` |

---

## 二、核心知识精讲（数形结合）

### 1. 接口约束集合关系图（`~T` 波浪号的集合含义）

```text
约束集合 Number = { ~int | ~int64 | ~float64 }

  ┌─────────────────────────────────────────┐
  │  int 家族 (~int)                         │
  │    ├── int (原生类型)                    │
  │    └── type MyInt int (派生类型 ✅ 命中) │
  ├─────────────────────────────────────────┤
  │  float64 家族 (~float64)                 │
  │    ├── float64                          │
  │    └── type Price float64 (✅ 命中)      │
  └─────────────────────────────────────────┘

若约束只写 `int` 而不加 `~`，则 `MyInt` 会被拒绝！
```

### 2. 接口 vs 泛型选型决策图

```mermaid
flowchart TD
    Q{"多个类型之间共享的是?"}
    Q -->|"相同行为契约, 但内部逻辑各不相同\n(例如: 邮件通知 vs 短信通知)"| Iface["选择 Interface (动态多态)"]
    Q -->|"完全相同的算法/容器逻辑, 仅数据类型不同\n(例如: Stack / Filter / Sum)"| Gen["选择 Generics (编译期类型安全复用)"]
```

---

## 三、动手运行与小练习

```bash
go run ./lessons/12_generics
```

**课后练习：**
1. 实现一个泛型函数 `Unique[T comparable](items []T) []T`，保持原切片顺序去重返回。
2. 给 `Stack[T]` 增加 `Peek() (T, bool)` 和 `Len() int` 方法。

---

上一课：[第 11 课](../11_interfaces_and_polymorphism/README.md) | 下一课：[第 13 课：包管理与可见性](../13_packages_and_visibility/README.md)
