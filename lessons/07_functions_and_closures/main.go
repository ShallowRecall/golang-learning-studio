// ============================================================================
// 第 07 课：函数、多返回值、可变参数与闭包
// ============================================================================
// 学习目标：
//   1. 掌握 Go 函数的多返回值与命名返回值（及裸 return 的注意事项）
//   2. 掌握可变参数（...T）的定义及切片展开传参（slice...）
//   3. 理解函数作为一等公民（高阶函数）的用法
//   4. 深入理解闭包（Closure）状态捕获与 Go 1.22+ 循环变量修复
//
// 运行方式：
//   go run ./lessons/07_functions_and_closures
// ============================================================================

package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("=== 1. 多返回值与命名返回值 ===")
	demoMultiAndNamedReturns()

	fmt.Println("\n=== 2. 可变参数 (...T) 与切片展开 ===")
	demoVariadic()

	fmt.Println("\n=== 3. 函数作为参数与返回值（高阶函数） ===")
	demoFirstClassFunctions()

	fmt.Println("\n=== 4. 闭包（Closure）与循环变量捕获 ===")
	demoClosures()
}

// [语法] 多返回值：(结果, error) 是 Go 最经典的函数签名规范
func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("除数不能为 0")
	}
	return a / b, nil
}

// [语法] 命名返回值：相当于在函数开头声明了 area 和 perimeter 变量
// [注意] 短函数可用裸 return；长函数尽量显式 return area, perimeter 以免降低可读性
func rectStats(w, h float64) (area, perimeter float64) {
	area = w * h
	perimeter = 2 * (w + h)
	return // 裸返回：自动返回命名变量当前的值
}

func demoMultiAndNamedReturns() {
	if res, err := safeDivide(10, 4); err != nil {
		fmt.Println("错误:", err)
	} else {
		fmt.Println("10 / 4 =", res)
	}

	area, peri := rectStats(3, 5)
	fmt.Printf("矩形面积=%.1f, 周长=%.1f\n", area, peri)
}

// [语法] 可变参数 nums ...int 在函数内部其实就是切片 []int，且必须放在参数列表最后一位
func sumAll(prefix string, nums ...int) (string, int) {
	total := 0
	for _, n := range nums {
		total += n
	}
	return prefix, total
}

func demoVariadic() {
	label, s1 := sumAll("直接传多个值", 1, 2, 3, 4)
	fmt.Println(label, "=", s1)

	// [语法] 将现有切片传给可变参数函数时，需要在切片后加 ... 展开
	slice := []int{10, 20, 30}
	label2, s2 := sumAll("切片展开传参", slice...)
	fmt.Println(label2, "=", s2)
}

// [语法] 使用 type 给函数签名起别名，代码更清晰（常见于中间件、回调策略）
type Transform func(int) int

func applyToSlice(nums []int, fn Transform) []int {
	out := make([]int, len(nums))
	for i, v := range nums {
		out[i] = fn(v)
	}
	return out
}

func demoFirstClassFunctions() {
	nums := []int{1, 2, 3, 4}
	// 传入匿名函数
	squared := applyToSlice(nums, func(n int) int {
		return n * n
	})
	fmt.Println("平方映射:", squared) // -> 输出: [1 4 9 16]
}

// [原理] 闭包 = 函数 + 它所引用的外部环境（自由变量）。
// 每次调用 makeCounter() 都会在堆上分配一个独立的 count 变量供返回的匿名函数持久持有。
func makeCounter(start int) func() int {
	count := start
	return func() int {
		count++
		return count
	}
}

func demoClosures() {
	c1 := makeCounter(0)
	c2 := makeCounter(100)

	fmt.Println("c1:", c1(), c1(), c1()) // -> 输出: 1 2 3
	fmt.Println("c2:", c2(), c2())       // -> 输出: 101 102（状态完全隔离）

	// [原理] Go 1.22+ 重要改进：for 循环每次迭代都会创建独立的循环变量实例！
	// 在 Go 1.21 及更早版本中，下面闭包全都会打印 2；在 Go 1.22+ 中正确打印 0, 1, 2。
	var funcs []func() int
	for i := range 3 {
		funcs = append(funcs, func() int {
			return i
		})
	}
	fmt.Print("循环闭包捕获结果: ")
	for _, fn := range funcs {
		fmt.Print(fn(), " ")
	}
	fmt.Println() // -> 输出: 0 1 2
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. 惯用返回顺序：(结果, error) 或 (结果, bool)。
  2. 可变参数 ...T 只能是最后一个参数，切片传参需加 slice... 展开。
  3. 命名返回值适合配合 defer 修改返回值（见下一课），普通长函数建议显式 return。
  4. Go 1.22+ 修复了 for 循环变量被闭包共享的历史经典坑，但并发读旧代码时仍需留意。
  5. 下一课：lessons/08_defer_panic_recover（defer 执行顺序、参数求值与异常处理）
================================================================================
*/
