# 第 05 课：映射（`map`）与集合（`Set`）模式

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 特性 | **Go (`map[K]V`)** | **Java (`HashMap<K,V>`)** | **Kotlin (`MutableMap<K,V>`)** | **Python (`dict`)** | **JS (`Map` / `{}`)** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 读不存在的 Key | 返回 Value **零值**（用 `v, ok` 区分） | 返回 `null` | 返回 `null`（可空类型 `V?`） | `d[k]` 抛 `KeyError`，`d.get(k)` 返回 `None` | 返回 `undefined` |
| 遍历顺序 | **故意随机化**（防依赖顺序） | `HashMap` 无序，`LinkedHashMap` 有序 | 默认 `linkedMapOf` 保插入序 | **保插入顺序**（3.7+） | `Map` **保插入顺序** |
| 未初始化写入 | `nil map` 写入直接 **panic** | `null` 调 `put` 抛 `NullPointerException` | 不可为空，编译期拦住 | 直接 `{}` 字面量初始化 | 直接 `new Map()` |
| 原生 Set | 无内置，惯用 **`map[T]struct{}`** | `HashSet<T>` | `mutableSetOf<T>()` | `set()` | `new Set()` |
| 并发安全性 | 并发读写直接 **fatal error**（用锁/`sync.Map`） | `ConcurrentHashMap` | 同 Java | GIL 保护单操作，但复合操作需锁 | 单线程事件循环无并发写冲突 |

---

## 二、核心知识精讲（数形结合）

### 1. `map[T]struct{}` vs `map[T]bool` 内存直观对比

为什么 Go 社区做 Set 宁愿多写几个字符 `struct{}{}` 也不用 `bool`？

```text
存储 100 万个元素的 Set 额外值空间对比:
  map[string]bool     ──► 每个 Entry Value 占 1 Byte  ──► ~1 MB 冗余标志位
  map[string]struct{} ──► 每个 Entry Value 占 0 Bytes ──► 0 字节开销! (纯 Key 哈希表)
```

### 2. `nil map` vs 已初始化空 `map` 状态流转

```mermaid
stateDiagram-v2
    [*] --> NilMap: var m map[string]int
    NilMap --> ZeroVal: "读 m[k] (安全返回 0)"
    NilMap --> CrashPanic: "写 m[k]=1 (panic崩溃!)"
    [*] --> InitMap: "m := make(map[string]int)"
    InitMap --> SafeRW: "读/写/delete 全安全"
```

### 3. `comma-ok` 判存决策树

```text
val, ok := scores["Charlie"]
 ├── ok == true   ──► 键存在！即使 val == 0 也是真实存进去的 0 分
 └── ok == false  ──► 键不存在！val 只是 int 类型的零值 0
```

---

## 三、动手运行与小练习

```bash
go run ./lessons/05_maps_and_sets
```

**课后练习：**
1. 统计一段英文句子中每个单词出现的次数（提示：`strings.Fields` + `map[string]int`），并按单词字母顺序打印结果。

---

上一课：[第 04 课](../04_arrays_and_slices/README.md) | 下一课：[第 06 课：指针与内存语义](../06_pointers_and_memory/README.md)
