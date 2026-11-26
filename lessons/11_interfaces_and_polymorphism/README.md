# 第 11 课：接口（`interface`）与多态 —— Go 的灵魂设计

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 接口与多态机制 | **Go** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 实现方式 | **隐式结构化实现**（鸭子类型 + 编译期检查） | 显式 `implements Iface` | 显式 `: Iface` | 动态鸭子类型 / `Protocol`（3.8+） | 动态鸭子类型（TS `implements` 隐式结构兼容） |
| 依赖方向 | **消费方定义小接口**，实现方零耦合 | 实现方必须 import 并依赖接口 | 同 Java | 无需继承即可满足 | 无需继承即可满足 |
| 任意类型表示 | `any`（`interface{}` 别名） | `Object` | `Any` | `object` / `Any` | `any`（动态无约束） |
| 类型判断 / 转换 | `v, ok := x.(T)` / `switch x.(type)` | `x instanceof T v` | `if (x is T)`（智能转换） | `isinstance(x, T)` | `typeof` / `instanceof` |
| 编译期契约验证 | `var _ Notifier = (*SMS)(nil)` | 编译器强检查 `implements` | 同 Java | 仅 mypy 等静态工具检查 | 无（除非用 TypeScript） |

---

## 二、核心知识精讲（数形结合）

### 1. 依赖关系对比：Java/Kotlin 显式实现 vs Go 隐式接口

```mermaid
flowchart LR
    subgraph JavaStyle["Java / Kotlin (实现方强依赖接口包)"]
        Impl1["EmailNotifier"] -->|"implements"| If1["Notifier 接口"]
    end
    subgraph GoStyle["Go (完全解耦: 调用方按需定义小接口)"]
        Caller["AlertService\n定义小接口 Notifier"] -.->|"只要求 Notify 方法"| Impl2["任意包里的 EmailNotifier"]
    end
```

### 2. 接口底层“胖指针”（Fat Pointer）与 `typed-nil` 陷阱图解

![接口胖指针双格子与 typed-nil 陷阱](../../assets/golang-learning-illustrations/04-interface-typed-nil.png)

这是 Go 面试与实战最高频的坑，用双格子内存图一眼看穿：

```text
接口变量在内存中共占 2 个指针大小 (16 Bytes on 64-bit):
+-----------------------+-----------------------+
|   tab / 动态类型 T    |    data / 动态值指针   |
+-----------------------+-----------------------+

情况 A: 真正的 nil 接口 (return nil)
+-----------------------+-----------------------+
|         nil           |          nil          |  ──► iface == nil 为 TRUE ✅
+-----------------------+-----------------------+

情况 B: typed-nil 陷阱 (var e *MyError = nil; return e)
+-----------------------+-----------------------+
|       *MyError        |          nil          |  ──► iface == nil 为 FALSE ❌ !!
+-----------------------+-----------------------+
       ▲ 非空! 导致整个接口判定为 != nil
```

### 3. 值类型与指针类型的方法集覆盖面积

```text
                [ 值接收者方法 ]      [ 指针接收者方法 ]
值类型 T             ✅ 包含               ❌ 不包含
指针类型 *T          ✅ 包含               ✅ 包含
```
- 因此：`*SMSNotifier` 满足 `Notifier`，而 `SMSNotifier{}` 值本身不满足。

---

## 三、动手运行与小练习

```bash
go run ./lessons/11_interfaces_and_polymorphism
```

**课后练习：**
1. 让第 10 课的 `User` 实现标准库内置接口 `fmt.Stringer`（即 `String() string` 方法），看看 `fmt.Println(u)` 会发生什么变化。
2. 自己手写一行 `var _ fmt.Stringer = (*User)(nil)` 验证编译期检查。

---

上一课：[第 10 课](../10_structs_and_methods/README.md) | 下一课：[第 12 课：泛型](../12_generics/README.md)
