# 第 04 课：数组（`Array`）与切片（`Slice`）

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 特性 | **Go (`[]T` 切片)** | **Java (`ArrayList<T>`)** | **Kotlin (`MutableList<T>`)** | **Python (`list`)** | **JS (`Array`)** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 定长 vs 动态 | 数组 `[N]T` 定长值拷贝；切片 `[]T` 动态 | `T[]` 定长引用；`ArrayList` 动态 | `Array` / `List` 只读；`MutableList` 动态 | `list` 始终动态 | `Array` 始终动态 |
| 切片操作 `s[1:3]` | **共享同一块底层数组内存**（视图） | `subList(1, 3)` 也共享底层视图 | `subList(1, 3)` 共享视图 | `lst[1:3]` **创建独立浅拷贝新列表** | `arr.slice(1, 3)` **创建新数组** |
| 追加元素 | `s = append(s, x)`（返回新切片头） | `list.add(x)`（原地修改） | `list.add(x)` | `lst.append(x)` | `arr.push(x)` |
| 传递语义 | 传参拷贝切片头（64 位平台通常 24B；改元素可见，扩容不可见） | 传对象引用（原地扩容外层也可见） | 同 Java | 传对象引用（原地 append 外层可见） | 传对象引用 |

> **关键思维转换**：Python 的 `lst[1:3]` 和 JS 的 `arr.slice(1, 3)` 都会新建副本；而 **Go 的 `s[1:3]` 是零拷贝视图**，直接和原切片共用底层内存！

---

## 二、核心知识精讲（数形结合）

### 1. 切片底层结构与“共享污染”几何图解

![切片共享底层覆写 vs 三下标限制容量](../../assets/golang-learning-illustrations/02-slice-shared-pollution.png)

```text
1) 初始 base := []int{1, 2, 3, 4, 5}
   base (Len=5, Cap=5) ──► [ 1 | 2 | 3 | 4 | 5 ]

2) 普通切片 sub := base[1:3]  (未限制 Cap!)
   sub  (Len=2, Cap=4) ──────┐
                             ▼
   base (Len=5, Cap=5) ──► [ 1 | 2 | 3 | 4 | 5 ]
                                         ▲
3) sub = append(sub, 999): 因为 Len(2) < Cap(4), 不扩容直接覆写!
                           [ 1 | 2 | 3 | 999 | 5 ]  <-- base[3] 被污染!

4) 安全三下标切片 sub2 := base[1:3:3]  (Cap = 3 - 1 = 2)
   sub2 (Len=2, Cap=2) ──► append 不再写入 base 的容量范围，但 [2, 3] 两个元素仍共享!
```

### 2. `append` 容量增长：示例值不是语言规范

`append` 只保证在需要时扩容，不保证固定倍数。具体轨迹取决于 Go 版本、元素大小和分配器实现。

本机 Go 1.27 amd64 对 `[]int` 连续 append 的一次观测：

```text
元素数:  0   1   2   3   4   5   6   7   8   9
Cap:     0   4   4   4   4   8   8   8   8  16
```

不要依赖 `cap` 的精确值。需要稳定容量时，用 `make([]T, 0, n)` 预分配。

三下标切片只阻止 `append` 覆盖原数组的容量范围，不会复制已有元素。需要真正独立副本时，用 `slices.Clone` 或 `copy`。

### 3. `nil` 切片 vs 空切片 vs Java/JS

| 类型 | 写法 | `== nil` | `append` 安全？ | JSON 序列化 |
| :--- | :--- | :---: | :---: | :--- |
| `nil` 切片 | `var s []int` | `true` | ✅ 安全 | `null` |
| 空切片 | `s := []int{}` | `false` | ✅ 安全 | `[]` |

> 需要输出 JSON `[]` 时，用 `make([]int, 0)` 或 `[]int{}`；`var s []int` 会输出 `null`。

---

## 三、动手运行与小练习

```bash
go run ./lessons/04_arrays_and_slices
```

**课后练习：**
1. 往一个初始 `var s []int` 连续 `append` 1000 个元素，记录 `cap` 的变化，并说明为什么不能依赖固定扩容倍数。
2. 使用 `slices.DeleteFunc` 过滤掉切片中的所有偶数。

---

上一课：[第 03 课](../03_control_flow/README.md) | 下一课：[第 05 课：Map 与 Set 模式](../05_maps_and_sets/README.md)
