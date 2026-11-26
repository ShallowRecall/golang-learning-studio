# 第 04 课：数组（`Array`）与切片（`Slice`）

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 特性 | **Go (`[]T` 切片)** | **Java (`ArrayList<T>`)** | **Kotlin (`MutableList<T>`)** | **Python (`list`)** | **JS (`Array`)** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 定长 vs 动态 | 数组 `[N]T` 定长值拷贝；切片 `[]T` 动态 | `T[]` 定长引用；`ArrayList` 动态 | `Array` / `List` 只读；`MutableList` 动态 | `list` 始终动态 | `Array` 始终动态 |
| 切片操作 `s[1:3]` | **共享同一块底层数组内存**（视图） | `subList(1, 3)` 也共享底层视图 | `subList(1, 3)` 共享视图 | `lst[1:3]` **创建独立浅拷贝新列表** | `arr.slice(1, 3)` **创建新数组** |
| 追加元素 | `s = append(s, x)`（返回新切片头） | `list.add(x)`（原地修改） | `list.add(x)` | `lst.append(x)` | `arr.push(x)` |
| 传递语义 | 传参拷贝 24B 切片头（改元素可见，扩容不可见） | 传对象引用（原地扩容外层也可见） | 同 Java | 传对象引用（原地 append 外层可见） | 传对象引用 |

> **关键思维转换**：Python 的 `lst[1:3]` 和 JS 的 `arr.slice(1, 3)` 都会新建副本；而 **Go 的 `s[1:3]` 是零拷贝视图**，直接和原切片共用底层内存！

---

## 二、核心知识精讲（数形结合）

### 1. 切片底层结构与“共享污染”几何图解

![切片共享底层覆写 vs 三下标加锁隔离](../../assets/golang-learning-illustrations/02-slice-shared-pollution.png)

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
   sub2 (Len=2, Cap=2) ──► Len==Cap, 下次 append 必触发分配新数组，彻底隔离 base!
```

### 2. `append` 容量增长曲线（小切片约 2 倍扩容，大切片平滑趋近 1.25 倍）

```text
Cap 变化轨迹 (连续 append 10 个元素):
元素数:  0   1   2   3   4   5   6   7   8   9  10
Cap:     0 → 1 → 2 → 4 → 4 → 8 → 8 → 8 → 8 → 16 ...
```

### 3. `nil` 切片 vs 空切片 vs Java/JS

| 类型 | 写法 | `== nil` | `append` 安全？ | JSON 序列化 |
| :--- | :--- | :---: | :---: | :--- |
| `nil` 切片 | `var s []int` | `true` | ✅ 安全 | `null` |
| 空切片 | `s := []int{}` | `false` | ✅ 安全 | `[]` |

---

## 三、动手运行与小练习

```bash
go run ./lessons/04_arrays_and_slices
```

**课后练习：**
1. 往一个初始 `var s []int` 连续 `append` 1000 个元素，打印每次 `cap` 变化时的比例（观察 Go 的扩容倍数规律）。
2. 使用 `slices.DeleteFunc` 过滤掉切片中的所有偶数。

---

上一课：[第 03 课](../03_control_flow/README.md) | 下一课：[第 05 课：Map 与 Set 模式](../05_maps_and_sets/README.md)
