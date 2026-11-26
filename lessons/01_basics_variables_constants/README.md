# 第 01 课：程序结构、变量、常量（`iota`）与格式化输出

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比（一眼迁移）

| 特性 | **Go** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 入口函数 | `package main` + `func main()` | `class Main { public static void main(String[] args) }` | `fun main()` | `if __name__ == "__main__":` | 顶层脚本直接执行 |
| 变量声明 | `var x int = 1` / `x := 1` | `int x = 1;` / `var x = 1;` | `var x = 1`（可变） | `x = 1` | `let x = 1;` |
| 不可变常量 | `const Pi = 3.14`（编译期） | `static final double PI = 3.14;` | `val x = 1` / `const val` | 无语法强制（约定 `PI = 3.14`） | `const PI = 3.14;`（绑定不可重赋） |
| 枚举生成 | `const` + `iota` 计数器 | `enum Status { PENDING, ... }` | `enum class Status` | `class Status(Enum):` | 对象字面量 / `Object.freeze` |
| 未使用变量 | **直接编译报错** | 仅 IDE 警告 | 仅 IDE 警告 | 允许 | 允许（Lint 工具警告） |
| 变量交换 | `a, b = b, a` | 需临时变量 `tmp` | 需临时变量 / `also` | `a, b = b, a` | `[a, b] = [b, a]` |

---

## 二、核心知识精讲（数形结合）

### 1. 程序初始化与启动链路

```mermaid
flowchart LR
    A["1. 导入包的包级 var / const"] --> B["2. 导入包的 init()"]
    B --> C["3. 本包 var / const"]
    C --> D["4. 本包 init()"]
    D --> E["5. main() 入口"]
```

- 与 Java 静态代码块 `static {}`、Kotlin `init {}` 类似，Go 的 `init()` 在 `main()` 之前自动执行且不能手动调用。

### 2. 变量遮蔽（Shadowing）作用域图解

```text
函数外层作用域:  val = "外层变量"  [内存地址 0x100]
    │
    └── if 代码块内部:
         val := "内层遮蔽"  [新分配地址 0x200]  <-- := 创建了新变量！0x100 未受影响
    │
    └── 回到外层:
         fmt.Println(val)   --> 读取 0x100，仍为 "外层变量"
```

> **提示**：在 JS（`let` 同名遮蔽）与 Go 中都会出现块级遮蔽；而在 Java 方法内不允许内层块定义同名局部变量。

### 3. `iota` 位掩码数值映射（数形结合）

```text
iota 行号     表达式                二进制(3bit)    十进制    权限含义
  0       _ = iota               000            0       跳过零值（防未初始化误判）
  1       PermRead  = 1<<(1-1)   001            1       只读
  2       PermWrite = 1<<(2-1)   010            2       可写
  3       PermExec  = 1<<(3-1)   100            4       可执行
----------------------------------------------------------------------
按位或组合: PermRead | PermWrite = 011            3       读写权限
```

### 4. `fmt.Printf` 调试占位符

| 占位符 | 效果 | 示例 |
| :--- | :--- | :--- |
| `%v` | 默认值输出 | `{Alice 25}` |
| `%+v` | 带结构体字段名（日志常用） | `{Name:Alice Age:25}` |
| `%#v` | 完整 Go 语法字面量 | `main.User{Name:"Alice", Age:25}` |
| `%T` | 变量类型 | `main.User` |

---

## 三、动手运行与小练习

```bash
go run ./lessons/01_basics_variables_constants
```

**课后练习：**
1. 在 `const` 块中定义一周七天枚举（`Mon = iota + 1` 到 `Sun`），并打印输出。
2. 故意定义一个未使用的局部变量，观察 Go 编译器的报错提示，体会“未使用即报错”的约束。

---

下一课：[第 02 课：基础数据类型、零值、类型转换与字符串](../02_data_types_and_strings/README.md)
