// ============================================================================
// 第 03 课：流程控制（if / for / switch）
// ============================================================================
// 学习目标：
//   1. 掌握 Go 中 if 的紧凑初始化写法（有效缩小变量作用域）
//   2. 掌握 Go 唯一的循环关键字 for 的 4 种形态及 Go 1.22+ 整数范围循环
//   3. 掌握 switch 的默认 break 特性、多条件匹配、无表达式写法与 fallthrough
//   4. 了解带标签的 break / continue（跳出多层循环）
//
// 运行方式：
//   go run ./lessons/03_control_flow
// ============================================================================

package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("=== 1. if 条件判断与初始化语句 ===")
	demoIf()

	fmt.Println("\n=== 2. for 循环的多种形态 ===")
	demoForLoops()

	fmt.Println("\n=== 3. switch 分支控制 ===")
	demoSwitch()

	fmt.Println("\n=== 4. 带标签的 break / continue ===")
	demoLabels()
}

func demoIf() {
	// [语法] Go 的 if 条件不需要括号 ()，但左大括号 { 必须紧跟在同一行！
	score := 85
	if score >= 90 {
		fmt.Println("优秀")
	} else if score >= 60 {
		fmt.Println("及格")
	} else {
		fmt.Println("不及格")
	}

	// [最佳实践] if 带前置初始化语句（在 Go 错误处理中极其常见）：
	// num 和 err 的作用域仅限于该 if / else 块内，不会污染外部函数作用域。
	if num, err := strconv.Atoi("42"); err != nil {
		fmt.Println("解析出错:", err)
	} else {
		fmt.Println("解析成功，num =", num)
	}
	// 此处无法访问 num 和 err
}

func demoForLoops() {
	// [语法] Go 没有 while 和 do-while，所有循环统一使用 for！

	// 形态 1：传统三段式（初始化; 条件; 后置）
	sum := 0
	for i := 1; i <= 5; i++ {
		sum += i
	}
	fmt.Println("形态1 累加 1..5 =", sum)

	// 形态 2：省略初始化与后置，等价于其他语言的 while
	n := 3
	for n > 0 {
		fmt.Print(n, " ")
		n--
	}
	fmt.Println()

	// 形态 3：无限循环（等价于 while(true)），配合 break 退出
	count := 0
	for {
		count++
		if count == 2 {
			continue // 跳过本次
		}
		if count > 3 {
			break // 跳出循环
		}
		fmt.Printf("无限循环 count=%d ", count)
	}
	fmt.Println()

	// 形态 4：for range 遍历切片 / 数组 / map / string / channel
	langs := []string{"Go", "Rust", "Python"}
	for idx, lang := range langs {
		fmt.Printf("[%d:%s] ", idx, lang)
	}
	fmt.Println()

	// 形态 5（Go 1.22+ 新特性）：直接 range 整数！非常适合重复 N 次的场景
	fmt.Print("range 整数 0..4: ")
	for i := range 5 {
		fmt.Print(i, " ")
	}
	fmt.Println()
}

func demoSwitch() {
	// [对比] 与 C/Java 不同，Go 的 switch 每个 case 末尾默认自动 break！
	day := "Sat"
	switch day {
	case "Mon", "Tue", "Wed", "Thu", "Fri": // [语法] 一个 case 可匹配多个值
		fmt.Println("工作日")
	case "Sat", "Sun":
		fmt.Println("周末")
	default:
		fmt.Println("未知日期")
	}

	// [语法] 无表达式的 switch（替代冗长的 if / else if / else 链，非常清晰！）
	temp := 28
	switch {
	case temp < 10:
		fmt.Println("天气寒冷")
	case temp >= 10 && temp < 26:
		fmt.Println("天气舒适")
	default:
		fmt.Println("天气炎热")
	}

	// [语法] 若确实需要穿透到下一个 case，必须显式写 fallthrough（较少用）
	level := 1
	switch level {
	case 1:
		fmt.Print("获得青铜奖励 -> ")
		fallthrough // 无条件执行紧邻的下一个 case 体（不再判断下一条 case 的条件）
	case 2:
		fmt.Println("同时体验白银通道")
	case 3:
		fmt.Println("黄金通道")
	}
}

func demoLabels() {
	// [语法] 在嵌套循环中，普通 break 只能跳出最内层循环；
	// 配合标签（Label）可以直接跳出指定的外层循环。
outer:
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			if i == 2 && j == 2 {
				fmt.Printf("命中 (%d,%d)，直接跳出外层循环\n", i, j)
				break outer
			}
			fmt.Printf("(%d,%d) ", i, j)
		}
	}
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. 格式化铁律：{ 必须跟在 if/for/switch 同行，不能另起一行（分号自动插入规则决定）。
  2. 只有 for 循环：for init; cond; post {} / for cond {} / for {} / for range。
  3. if 初始化：if v, err := f(); err != nil {} 是 Go 最常用的错误检查模式。
  4. switch 默认 break：支持多值匹配、无条件表达式，穿透需显式 fallthrough。
  5. 下一课：lessons/04_arrays_and_slices（数组、切片底层原理与扩容陷阱）
================================================================================
*/
