// ============================================================================
// 第 12 课：泛型（Generics）—— 类型安全的代码复用（Go 1.18+）
// ============================================================================
// 学习目标：
//   1. 掌握泛型函数与泛型结构体/类型的语法 [T Constraint]
//   2. 理解内置约束 any 与 comparable 的使用场景
//   3. 掌握联合类型约束（int | float64）与波浪号 ~（底层类型近似匹配）
//   4. 了解 cmp 标准库与“何时该用泛型 vs 何时该用接口”
//
// 运行方式：
//   go run ./lessons/12_generics
// ============================================================================

package main

import (
	"cmp"
	"fmt"
)

// ============================================================================
// 1. 自定义约束（Constraint）与波浪号 ~
// ============================================================================

// [语法] 使用 | 联合多种类型作为约束；使用 ~T 表示“T 本身以及所有以 T 为底层类型的自定义类型”。
type Number interface {
	~int | ~int64 | ~float64
}

// 自定义类型 MyInt 的底层类型是 int，因为上面写了 ~int，所以 MyInt 也满足 Number！
type MyInt int

// [语法] 泛型函数：在函数名后加类型参数列表 [T Number]
func Sum[T Number](items []T) T {
	var total T
	for _, item := range items {
		total += item
	}
	return total
}

// [语法] 使用标准库 cmp.Ordered（包含所有支持 <, <=, >, >= 的数值和字符串）
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// [语法] comparable 内置约束：表示类型必须支持 == 和 !=（因此可以作为 map 的 Key）
func KeysToSlice[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// ============================================================================
// 2. 泛型数据结构（如通用栈 Stack[T] / 通用响应体 Result[T]）
// ============================================================================

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		// [语法] 泛型中构造 T 的零值：var zero T
		var zero T
		return zero, false
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return last, true
}

// 泛型转换函数 Map：同时包含输入类型 T 和输出类型 R
func MapSlice[T any, R any](in []T, fn func(T) R) []R {
	out := make([]R, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}

func main() {
	fmt.Println("=== 1. 泛型函数与类型推断 ===")
	// 大多数情况下编译器能自动推断类型参数，无需手写 Sum[int](...)
	fmt.Println("Sum([]int):", Sum([]int{1, 2, 3, 4}))
	fmt.Println("Sum([]float64):", Sum([]float64{1.5, 2.5}))
	fmt.Println("Sum([]MyInt) (~近似约束):", Sum([]MyInt{10, 20}))
	fmt.Println("Max(string):", Max("apple", "banana"))

	fmt.Println("\n=== 2. comparable 与 MapSlice ===")
	ages := map[string]int{"Alice": 20, "Bob": 25}
	fmt.Println("KeysToSlice:", KeysToSlice(ages))
	fmt.Println("MapSlice 转字符串:", MapSlice([]int{1, 2, 3}, func(n int) string {
		return fmt.Sprintf("#%d", n)
	}))

	fmt.Println("\n=== 3. 泛型结构体 Stack[T] ===")
	var st Stack[string] // 实例化泛型类型时必须显式提供类型参数 [string]
	st.Push("first")
	st.Push("second")
	for {
		val, ok := st.Pop()
		if !ok {
			break
		}
		fmt.Println("Pop:", val)
	}
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. 何时用接口 vs 泛型？
     - 行为多态（不同类型各自实现不同逻辑，如 Email/SMS 发送通知）-> 用接口。
     - 数据结构与通用算法（逻辑完全相同，只是元素类型不同，如切片工具、栈/队列）-> 用泛型。
  2. 约束中的 ~T 允许匹配 type MyInt int 这样的派生类型。
  3. 泛型内部返回零值写法：var zero T; return zero。
  4. 下一课：lessons/13_packages_and_visibility（包管理、导出规则与多文件组织）
================================================================================
*/
