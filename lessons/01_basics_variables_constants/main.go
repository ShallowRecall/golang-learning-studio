// ============================================================================
// 第 01 课：程序结构、变量、常量（iota）与格式化输出
// ============================================================================
// 学习目标：
//   1. 理解 Go 程序的基本结构（package / import / init / main）
//   2. 掌握变量的 4 种声明方式、类型推导与短变量声明（:=）的避坑点
//   3. 掌握 const 常量与 iota 枚举生成器的常见用法
//   4. 熟悉 fmt 包常用格式化占位符（%v, %+v, %#v, %T 等）
//
// 运行方式：
//   go run ./lessons/01_basics_variables_constants
// ============================================================================

// [语法] 每个 Go 源文件必须以 package 声明开头。
// 只有 package main 中的 main() 函数才能被编译为可执行程序。
package main

import (
	"fmt"
	// [语法] 导入包但只执行它的 init() 初始化，不直接引用其函数时，可用 _ 别名：
	// _ "net/http/pprof"
)

// ============================================================================
// 1. 包级变量与 init() 初始化顺序
// ============================================================================

// [语法] 包级作用域（函数外部）只能使用 var / const / type / func，不能使用 :=
var packageTitle = "Golang 第 01 课"

// [语法] 批量声明多个变量（常用于包级配置或默认值）
var (
	defaultPort int    = 8080
	defaultHost string = "127.0.0.1"
	isDebug     bool   // 未赋值时自动获得“零值”（bool 的零值是 false）
)

// [原理] init() 会在 main() 之前自动执行，且无需手动调用。
// 执行顺序：导入包的常量/变量 -> 导入包的 init() -> 本包变量 -> 本包 init() -> main()
func init() {
	fmt.Println("[init] 包初始化完成，默认地址:", defaultHost, defaultPort)
}

// ============================================================================
// 2. 常量（const）与枚举神器（iota）
// ============================================================================

// [语法] 常量在编译期确定值，运行期不可修改。
// [原理] 无类型常量（如 Pi）精度极高，赋值时再按上下文决定具体类型。
const Pi = 3.141592653589793

// [语法] iota 是 Go 的常量计数器，在每个 const 块起始处重置为 0，每新增一行自动 +1。
const (
	StatusPending = iota // 0
	StatusRunning        // 1（省略表达式时，沿用上一行的 iota 表达式）
	StatusSuccess        // 2
	StatusFailed         // 3
)

// [最佳实践] 使用 _ 跳过 0 值（避免把未初始化的零值误判为有效权限），并配合位运算定义权限掩码。
const (
	_         = iota            // 0: 跳过
	PermRead  = 1 << (iota - 1) // 1 << 0 = 1 (二进制 001)
	PermWrite                   // 1 << 1 = 2 (二进制 010)
	PermExec                    // 1 << 2 = 4 (二进制 100)
)

// [注意] iota 只在同一个 const 块内递增，新的 const 块会重新归零。
const (
	KB = 1 << (10 * (iota + 1)) // 1 << 10 = 1024
	MB                          // 1 << 20 = 1048576
	GB                          // 1 << 30 = 1073741824
)

func main() {
	fmt.Println("=== 1. 变量声明的 4 种写法 ===")
	demoVariables()

	fmt.Println("\n=== 2. 变量交换与空白标识符 _ ===")
	demoSwapAndBlank()

	fmt.Println("\n=== 3. 变量遮蔽（Shadowing）经典陷阱 ===")
	demoShadowingTrap()

	fmt.Println("\n=== 4. 常量与 iota ===")
	demoConstants()

	fmt.Println("\n=== 5. fmt 常用格式化占位符 ===")
	demoFmtVerbs()
}

func demoVariables() {
	// 写法 1：标准声明（显式指定类型，不赋值则为零值）
	var age int
	age = 20

	// 写法 2：声明并赋值
	var name string = "Recall"

	// 写法 3：类型推导（由右侧值自动推断类型）
	var score = 95.5 // 自动推导为 float64

	// 写法 4：短变量声明 :=（函数内部最常用！）
	// [注意] := 至少要有一个新变量，且只能在函数内部使用
	city := "Shenzhen"
	x, y := 10, "Go" // 同时声明多个不同类型的变量

	fmt.Printf("age=%d, name=%s, score=%.1f, city=%s, x=%d, y=%s, isDebug=%v\n",
		age, name, score, city, x, y, isDebug)
	// -> 输出: age=20, name=Recall, score=95.5, city=Shenzhen, x=10, y=Go, isDebug=false
}

func demoSwapAndBlank() {
	a, b := 1, 2
	// [语法] Go 支持多重赋值，交换两个变量无需临时变量 tmp
	a, b = b, a
	fmt.Printf("交换后: a=%d, b=%d\n", a, b)
	// -> 输出: 交换后: a=2, b=1

	// [语法] 空白标识符 _ 用于丢弃不需要的返回值。
	// [注意] Go 规定：函数内声明的局部变量或导入的包“必须被使用”，否则编译报错！
	quotient, _ := divide(10, 3)
	fmt.Println("只保留商:", quotient)
	// -> 输出: 只保留商: 3
}

func divide(a, b int) (int, int) {
	return a / b, a % b
}

func demoShadowingTrap() {
	val := "外层变量"
	if true {
		// [避坑] 在内层代码块中使用 := 会创建一个全新的同名局部变量，
		// 而不是修改外层的 val！这称为“变量遮蔽（Shadowing）”。
		val := "内层遮蔽变量"
		fmt.Println("if 内部:", val) // -> 输出: if 内部: 内层遮蔽变量
	}
	fmt.Println("if 外部:", val) // -> 输出: if 外部: 外层变量（未被修改！）
}

func demoConstants() {
	fmt.Printf("任务状态: Pending=%d, Running=%d, Success=%d, Failed=%d\n",
		StatusPending, StatusRunning, StatusSuccess, StatusFailed)
	// -> 输出: 任务状态: Pending=0, Running=1, Success=2, Failed=3

	userPerm := PermRead | PermWrite
	fmt.Printf("权限掩码: Read=%03b, Write=%03b, Exec=%03b, User=%03b\n",
		PermRead, PermWrite, PermExec, userPerm)
	// -> 输出: 权限掩码: Read=001, Write=010, Exec=100, User=011

	fmt.Printf("单位换算: 1KB=%d, 1MB=%d, 1GB=%d\n", KB, MB, GB)
}

func demoFmtVerbs() {
	type User struct {
		Name string
		Age  int
	}
	u := User{Name: "Alice", Age: 25}

	// [最佳实践] 调试时 %+v（带字段名）和 %#v（Go 语法格式）极其好用
	fmt.Printf("%%v  默认格式:   %v\n", u)   // -> {Alice 25}
	fmt.Printf("%%+v 带字段名:   %+v\n", u)  // -> {Name:Alice Age:25}
	fmt.Printf("%%#v Go 语法态:  %#v\n", u) // -> main.User{Name:"Alice", Age:25}
	fmt.Printf("%%T  打印类型:   %T\n", u)   // -> main.User
	fmt.Printf("%%q  带引号转义: %q\n", "hello\nworld")
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. 声明方式：包级用 var/const；函数内优先用 := 。
  2. 未使用报错：未使用的局部变量和未使用的 import 都会直接编译失败。
  3. 零值安全：声明但未赋值的变量有确定零值（数值 0、bool false、string ""）。
  4. iota：const 块中从 0 开始逐行 +1，常用于枚举和位掩码。
  5. 下一课：lessons/02_data_types_and_strings（基础数据类型、转换与字符串/rune）
================================================================================
*/
