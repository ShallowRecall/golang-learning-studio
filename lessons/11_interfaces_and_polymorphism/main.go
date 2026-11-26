// ============================================================================
// 第 11 课：接口（Interface）与多态 —— Go 的灵魂设计
// ============================================================================
// 学习目标：
//   1. 理解 Go 的“非侵入式 / 鸭子类型（Duck Typing）”隐式接口实现
//   2. 理解接口在底层内存中的“胖指针”（type, value）及经典 typed-nil 陷阱
//   3. 掌握类型断言（Type Assertion）与类型选择（Type Switch）
//   4. 理解空接口 any (interface{}) 与小接口原则
//
// 运行方式：
//   go run ./lessons/11_interfaces_and_polymorphism
// ============================================================================

package main

import "fmt"

// ============================================================================
// 1. 定义接口：面向行为契约，而不是具体实现
// ============================================================================

// [最佳实践] Go 推崇“小接口”（通常只有 1~3 个方法），如标准库 io.Reader / io.Writer / fmt.Stringer。
type Notifier interface {
	Notify(msg string) error
}

type EmailNotifier struct {
	Address string
}

// EmailNotifier 无需写 `implements Notifier`，只要方法签名完全一致即自动实现接口！
func (e EmailNotifier) Notify(msg string) error {
	fmt.Printf("[Email -> %s] %s\n", e.Address, msg)
	return nil
}

type SMSNotifier struct {
	Phone string
}

// [注意] 这里刻意使用指针接收者 (*SMSNotifier)，用于演示方法集区别：
//   - 值类型 T 的方法集只包含“值接收者”方法
//   - 指针类型 *T 的方法集包含“值接收者 + 指针接收者”所有方法
//
// 因此：*SMSNotifier 实现了 Notifier，但值类型的 SMSNotifier 本身没有实现 Notifier！
func (s *SMSNotifier) Notify(msg string) error {
	fmt.Printf("[SMS -> %s] %s\n", s.Phone, msg)
	return nil
}

// [语法] 编译期断言：在编译阶段验证某个类型是否完整实现了接口（零运行时开销）
var (
	_ Notifier = EmailNotifier{}
	_ Notifier = (*SMSNotifier)(nil)
)

func sendAlert(n Notifier, msg string) {
	if err := n.Notify(msg); err != nil {
		fmt.Println("发送失败:", err)
	}
}

func main() {
	fmt.Println("=== 1. 隐式实现与多态 ===")
	demoPolymorphism()

	fmt.Println("\n=== 2. 空接口 any、类型断言与 Type Switch ===")
	demoAnyAndAssertions()

	fmt.Println("\n=== 3. 接口底层的 typed-nil 经典大坑 ===")
	demoTypedNilTrap()
}

func demoPolymorphism() {
	notifiers := []Notifier{
		EmailNotifier{Address: "dev@example.com"},
		&SMSNotifier{Phone: "13800138000"},
	}

	for _, n := range notifiers {
		sendAlert(n, "CPU 使用率超过 90%")
	}
}

func demoAnyAndAssertions() {
	// [语法] Go 1.18+ 引入 `any` 作为 `interface{}` 的等价别名，表示可容纳任意类型值。
	items := []any{"Golang", 127, true, EmailNotifier{Address: "a@b.com"}}

	for _, item := range items {
		// [语法] 安全的类型断言（comma-ok），失败不会 panic
		if s, ok := item.(string); ok {
			fmt.Println("断言出字符串:", s)
			continue
		}

		// [语法] Type Switch：多类型分支匹配，极其清晰
		switch v := item.(type) {
		case int:
			fmt.Println("匹配到整数:", v*2)
		case bool:
			fmt.Println("匹配到布尔:", v)
		case Notifier:
			_ = v.Notify("在 Type Switch 中识别出 Notifier")
		default:
			fmt.Printf("其他未知类型: %T\n", v)
		}
	}
}

// ============================================================================
// 4. 接口的“胖指针”结构与 typed-nil 陷阱
// ============================================================================
// [原理] 接口变量在底层占用 2 个机器字（16 字节）：(itab/动态类型 T, 动态值指针 data)。
// 只有当“动态类型”和“动态值”同时为 nil 时，接口变量 `iface == nil` 才为 true！

type MyError struct{}

func (e *MyError) Error() string { return "custom error" }

func buggyReturnError(fail bool) error {
	var err *MyError = nil // 此时 err 是一个带有具体类型 *MyError 的 nil 指针
	if fail {
		err = &MyError{}
	}
	// [避坑] 当 fail=false 时，返回的是 (type=*MyError, val=nil) 包装成的 error 接口！
	// 这个接口本身不为 nil！（type 字段非空）
	return err
}

func fixedReturnError(fail bool) error {
	if fail {
		return &MyError{}
	}
	// [最佳实践] 无错误时务必直接显式 return nil！
	return nil
}

func demoTypedNilTrap() {
	e1 := buggyReturnError(false)
	fmt.Printf("buggy: e1 == nil ? %v  (实际内部: type=%T, val=%v)\n", e1 == nil, e1, e1)
	// -> 输出: buggy: e1 == nil ? false !! （极易导致调用方误判为有错误！）

	e2 := fixedReturnError(false)
	fmt.Printf("fixed: e2 == nil ? %v\n", e2 == nil)
	// -> 输出: fixed: e2 == nil ? true
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. 隐式实现：不用显式声明 implements；推荐先写实现，按调用方需求“消费侧定义小接口”。
  2. any 等价于 interface{}；解析动态类型用 v, ok := x.(T) 或 switch v := x.(type)。
  3. 指针接收者实现接口时，只有 *T 满足接口，值 T 不满足。
  4. 接口 == nil 要求“类型 + 值”全为 nil；返回 error 时无错误请直接 return nil。
  5. 下一课：lessons/12_generics（Go 泛型：类型参数、约束与标准库泛型工具）
================================================================================
*/
