# 第 13 课：包管理（`Package / Module`）与可见性规则

对应代码：[main.go](./main.go) | 子包：[helper/mathutil.go](./helper/mathutil.go)

---

## 一、五语言横向对比

| 模块与可见性 | **Go** | **Java** | **Kotlin** | **Python** | **JS (ESM)** |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 依赖管理文件 | `go.mod` / `go.sum` | `pom.xml` / `build.gradle` | `build.gradle.kts` | `pyproject.toml` / `requirements.txt` | `package.json` / `package-lock.json` |
| 可见性关键字 | **无关键字！靠首字母大小写** | `public`/`protected`/包默认/`private` | `public`/`internal`/`protected`/`private` | 无强约束（约定 `_private`） | `export` 导出，未 `export` 即私有 |
| 模块内部隔离 | **`internal/` 目录**（编译器强拦截） | Java 9+ JPMS `module-info.java` | `internal` 关键字（同 Gradle 模块） | 仅靠命名约定 | `package.json` `exports` 字段 |
| 包与目录关系 | **同一目录所有 `.go` 同属一个包** | 包名对应目录，一类一文件 | 包名可与目录不同 | 目录 + `__init__.py` | 每个 `.js`/`.mjs` 文件是一个模块 |
| 循环依赖 | **严格禁止，直接编译失败** | 允许类间相互引用 | 允许 | 运行期易引发 `ImportError` | 运行期允许（但初始化顺序易踩坑） |

---

## 二、核心知识精讲（数形结合）

### 1. 可见性边界与 `internal/` 隔离示意图

```text
goWorkSpace/  (go.mod: module goWorkSpace)
├── lessons/13_packages_and_visibility/
│   ├── main.go                       (package main)
│   └── helper/
│       └── mathutil.go               (package helper)
│           ├── DefaultRate           [大写] ──► main.go 可访问 ✅
│           ├── NewWallet()           [大写] ──► main.go 可访问 ✅
│           ├── Wallet.Owner          [大写] ──► main.go 可直接读写 ✅
│           ├── Wallet.balance        [小写] ──► 仅 helper 包内可读写 ❌
│           └── sanitizeAmount()      [小写] ──► 仅 helper 包内可调用 ❌
```

```mermaid
flowchart TB
    Ext["外部模块 github.com/other/app"] -->|"X 禁止导入 internal"| InternalPkg["myproj/pkg/internal/secret"]
    Parent["myproj/pkg/service"] -->|"OK 仅父目录树允许导入"| InternalPkg
```

### 2. 导入路径拼写公式

```text
import 路径 = go.mod 中的 module 名称  +  "/"  +  相对根目录的文件夹路径
            = "goWorkSpace"            +  "/"  +  "lessons/13_packages_and_visibility/helper"
```

### 3. `go mod` 常用工作流

```bash
go mod tidy                 # 补齐或移除当前模块依赖
go list -m all              # 查看模块及其依赖版本
go mod why example.com/pkg  # 解释某个包为何被依赖
go mod download             # 下载 go.mod 中声明的依赖
go install example.com/tool@latest  # 安装命令行工具
```

- `go.sum` 在需要外部依赖时生成；纯标准库项目可以没有它。
- 本地学习用 `module goWorkSpace` 可以运行。
- 公开模块应使用可导入的仓库路径，例如 `github.com/<user>/golang-learning-studio`。

---

## 三、动手运行与小练习

```bash
go run ./lessons/13_packages_and_visibility
```

**课后练习：**
1. 在 `helper/` 目录下新建一个 `helper/extra.go`（同样声明 `package helper`），尝试在里面直接访问 `mathutil.go` 的私有常量 `internalSecretOffset` 并提供一个导出函数供 `main.go` 调用。

---

上一课：[第 12 课](../12_generics/README.md) | 下一课：[第 14 课：Goroutine 与 Channel](../14_goroutines_and_channels/README.md)
