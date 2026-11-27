# 第 02 课：基础数据类型、零值、类型转换与字符串（`byte` vs `rune`）

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 特性 | **Go** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 隐式数值转换 | **完全禁止**（必须 `int64(a)`） | 允许小转大（`int` → `long`） | **禁止**（必须 `a.toLong()`） | 自动大数高精度 | 全部 `number`（双精度浮点） |
| 未初始化默认值 | 局部变量也保证零值（`0`/`""`/`false`） | 局部变量**编译报错**，字段有默认值 | 局部变量**必须赋值**，支持 `?` 可空 | 无声明概念 | `undefined` |
| 字符串底层编码 | **UTF-8 字节序列**（`[]byte`） | UTF-16 `char[]`/`byte[]` | UTF-16（同 JVM） | Unicode 码点序列 | UTF-16 码元序列 |
| `len(s)` 含义 | **UTF-8 字节数**（中文占 3） | `s.length()` 返回 UTF-16 码元数 | `s.length` 同 Java | `len(s)` 返回**字符数** | `s.length` 返回 UTF-16 码元数 |
| 多行原始字符串 | `` `raw\nstring` `` | `"""text block"""`（Java 15+） | `"""raw string"""` | `r"""raw"""` | `` `template ${x}` `` |
| 高效拼接 | `strings.Builder` | `StringBuilder` | `buildString {}` | `"".join(list)` | `arr.join("")` / 模板串 |

---

## 二、核心知识精讲（数形结合）

### 1. UTF-8 内存分布图：为什么 `len("Go语言") == 8`？

![按 byte 硬剪 vs rune 整块端走](../../assets/golang-learning-illustrations/01-utf8-byte-vs-rune.png)

```text
字符串:        "G"        "o"           "语"                     "言"
类型/字节:   [0x47]     [0x6f]     [0xe8 0xaf 0xad]         [0xe8 0xa8 0x80]
byte 下标:     0          1          2    3    4              5    6    7
               └──1B──┘   └──1B──┘   └──────3 Bytes──────┘    └──────3 Bytes──────┘
                                             │                        │
rune 视角:   rune[0]='G' rune[1]='o'      rune[2]='语'             rune[3]='言'
```

- **结论一目了然**：
  - `len("Go语言")` 数的是底层格子数 = **8**（`byte` 数）。
  - `utf8.RuneCountInString("Go语言")` 数的是完整字符个数 = **4**（`rune` 数）。
  - 用 `s[2]` 取出来的是 `0xe8`（半个乱码字节）；用 `for idx, r := range s` 会自动跳 `idx = 0, 1, 2, 5` 按完整 `rune` 解码！
  - `rune` 是一个 Unicode 码点，不等于用户看到的字素簇；emoji ZWJ、组合音标等还需要 grapheme cluster 切分。

### 2. 类型转换与避坑流向

```mermaid
flowchart LR
    Int["整数 65"] -->|"strconv.Itoa(65)"| StrDigits["字符串 '65' (数字文本)"]
    Int -->|"string(rune(65))"| StrChar["字符串 'A' (Unicode 字符)"]
    Str["字符串 '123'"] -->|"strconv.Atoi"| Parsed["int 123 + err"]
```

- **Go vs Kotlin 共鸣**：Go 与 Kotlin 一样极度严格，连 `int` 与 `int64` 相加都拒绝隐式提升，消除了静默溢出隐患。

---

## 三、动手运行与小练习

```bash
go run ./lessons/02_data_types_and_strings
```

**课后练习：**
1. 写一个函数 `reverseString(s string) string`，输入 `"Go语言真棒"`，确保反转后中文不乱码（提示：先转 `[]rune`）。
2. 使用反引号 `` `...` `` 定义一段多行 JSON 字符串并打印。

---

上一课：[第 01 课](../01_basics_variables_constants/README.md) | 下一课：[第 03 课：流程控制](../03_control_flow/README.md)
