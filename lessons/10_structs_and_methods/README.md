# 第 10 课：结构体（`struct`）、方法（Method）与组合（Embedding）

对应代码：[main.go](./main.go)

---

## 一、五语言横向对比

| 面向对象 / 数据模型 | **Go** | **Java** | **Kotlin** | **Python** | **JS** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 数据载体 | `struct`（无 `class`） | `class` / `record` | `class` / `data class` | `class` / `@dataclass` | `class` / 普通对象 `{}` |
| 继承支持 | **❌ 不支持继承**（用匿名嵌入组合） | `extends` 单继承 | `:` 单继承（默认 `final` 需 `open`） | 支持多继承 | `extends` 原型链单继承 |
| 方法绑定方式 | **接收者参数**写在 `func` 前 `(a *Account)` | 类体内部成员方法（隐式 `this`） | 类内部方法 / 顶层扩展函数 `fun Account.foo()` | 类内部 `def foo(self):` | 类内部方法（`this` 动态绑定） |
| 构造器 | 无语法关键字，惯例 `NewXxx()` | 构造方法 `User(...)` | 主/次构造器 `constructor` | `__init__(self, ...)` | `constructor(...)` |
| 元数据注解 | Struct Tag `` `json:"id"` `` | `@Annotation` | `@Annotation` | 装饰器 / `Field(...)` | TS Decorator / 无原生 |

> **Kotlin 开发者惊喜点**：Go 的方法接收者 `func (a *Account) Deposit(...)` 在形式和直觉上非常像 Kotlin 的扩展函数 `fun Account.deposit(...)`，只是定义在同一个包里！

---

## 二、核心知识精讲（数形结合）

### 1. 组合（Embedding）vs 传统继承结构图

![无继承：匿名嵌入组合与字段自动提升](../../assets/golang-learning-illustrations/07-struct-embedding.png)

```mermaid
flowchart TB
    subgraph Inheritance["Java / Kotlin / Python 继承 (Is-A, 强耦合)"]
        Parent["BaseModel"] -->|"extends (子类依赖父类全部)"| Child["Article"]
    end
    subgraph Composition["Go 组合嵌入 (Has-A + 自动委托提升)"]
        A["Article"] -->|"包含匿名字段 BaseModel"| B["BaseModel (ID, AuditInfo)"]
        A -.->|"直接访问 art.ID / art.AuditInfo()"| B
    end
```

### 2. 值接收者 vs 指针接收者内存视图

```text
acc := Account{Owner: "Alice", Balance: 100}

1) 值接收者 func (a Account) Summary():
   收到 acc 的完整值拷贝 ──► 只读安全，无法改写外层 acc.Balance

2) 指针接收者 func (a *Account) Deposit(50):
   收到 &acc 地址 ──► 直接把外层 acc.Balance 从 100 改成 150!
   (即使你写的是 acc.Deposit(50)，Go 编译器也会自动帮你转成 (&acc).Deposit(50))
```

---

## 三、动手运行与小练习

```bash
go run ./lessons/10_structs_and_methods
```

**课后练习：**
1. 给 `Account` 新增一个 `Withdraw(amount float64) error` 方法，当余额不足时返回 `error`，成功时扣减余额。
2. 思考并尝试实现一个简单的 **Functional Options 模式**（`type Option func(*Server)`）来配置可选参数。

---

上一课：[第 09 课](../09_error_handling/README.md) | 下一课：[第 11 课：接口与多态](../11_interfaces_and_polymorphism/README.md)
