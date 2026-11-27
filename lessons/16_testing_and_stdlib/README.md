# 第 16 课：高频标准库（`JSON` / `Time`）与工程测试指南

对应代码：[main.go](./main.go) | 测试文件：[calc_test.go](./calc_test.go)

---

## 一、五语言横向对比

| 工程与标准库 | **Go** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| JSON 序列化 | 内置 `encoding/json` + Tag | Jackson / Gson（`@JsonProperty`） | `kotlinx.serialization` | 内置 `json` / `pydantic` | 原生 `JSON.stringify` / `parse` |
| 时间格式化模板 | **参考时间 `"2006-01-02 15:04:05"`** | `DateTimeFormatter("yyyy-MM-dd")` | 同 Java / `kotlinx-datetime` | `strftime("%Y-%m-%d %H:%M:%S")` | `Intl.DateTimeFormat` / `dayjs` |
| 单元测试工具 | **原生内置 `go test` + `testing` 包** | 第三方 JUnit 5 | JUnit 5 / Kotest | 内置 `unittest` / `pytest` | Jest / Vitest / `node:test` |
| 表格驱动测试 | 切片 + `for` + `t.Run(...)` | `@ParameterizedTest` | `withData` / 循环 | `@pytest.mark.parametrize` | `test.each([...])` |
| 基准压测 | **原生内置 `go test -bench=.`** | 需借助 JMH 框架 | JMH / `kotlinx-benchmark` | `timeit` / `pytest-benchmark` | `tinybench` / `mitata` |

---

## 二、核心知识精讲（数形结合）

### 1. Go 时间魔法模板记忆图（1-2-3-4-5-6 序列）

为什么别人是 `YYYY-MM-DD`，Go 偏偏是 `2006-01-02 15:04:05`？按美国惯例把月日时分秒年排成一串连续数字即可秒记：

```text
字符串模板:   01  /  02    03 : 04 : 05  PM   '06    -0700
对应数字规律:  1  月  2 日  下午3点 4分  5秒     2006年  UTC-7时区
              └──┬──┘ └──┬──┘  └──┬──┘ └──┬──┘ └──┬──┘ └───┬───┘  └───┬───┘
24小时制换算:    01      02       15      04     05      2006     -0700

常用内置常量 (Go 1.20+):
  time.DateOnly ──► "2006-01-02"
  time.TimeOnly ──► "15:04:05"
  time.DateTime ──► "2006-01-02 15:04:05"
```

### 2. Struct Tag 控制 JSON 输出映射图

```text
Go 结构体字段                     JSON Tag                        序列化结果
OrderID   string   ──►  `json:"order_id"`           ──►  "order_id": "ORD-2026-001"
Remark    string   ──►  `json:"remark,omitempty"`   ──►  (值为 "" 时整行省略!)
SecretKey string   ──►  `json:"-"`                  ──►  (永远忽略, 不出现在 JSON 中)
```

> 金额不要用 `float64` 表示。示例改用整数分（`amount_cents`），生产代码可选择整数分、字符串或十进制类型。

### 3. 表格驱动测试（Table-Driven Test）执行流

```mermaid
flowchart LR
    Cases["测试用例表 []struct{name, a, b, want}"] --> Loop["for _, tc := range tests"]
    Loop --> Sub["t.Run(tc.name, ...) 启动独立子测试"]
    Sub --> Assert{"got == tc.want ?"}
    Assert -->|是| Pass["PASS (继续下一组)"]
    Assert -->|否| Fail["t.Errorf 精确定位失败用例名"]
```

---

## 三、动手运行与小练习

```bash
# 运行示例程序
go run ./lessons/16_testing_and_stdlib

# 运行单元测试（-v 显示每条子测试详情）
go test -v ./lessons/16_testing_and_stdlib

# 运行基准测试与内存分配统计
go test -bench=. -benchmem ./lessons/16_testing_and_stdlib

# 查看测试覆盖率
go test -cover ./lessons/16_testing_and_stdlib
```

**课后练习：**
1. 在 `main.go` 中新增一个 `Divide(a, b int) (int, error)` 函数，并在 `calc_test.go` 中为它补充表格驱动测试（覆盖正常整除与除数为 `0` 报错两种情况）。

---

上一课：[第 15 课](../15_sync_and_context/README.md) | 下一课：[第 17 课：Go 1.23~1.27 现代新特性](../17_modern_go_features/README.md)
