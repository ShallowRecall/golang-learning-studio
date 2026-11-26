// ============================================================================
// 第 08 课：延迟执行（defer）与异常恢复（panic / recover）
// ============================================================================
// 学习目标：
//   1. 掌握 defer 的 LIFO（后进先出）执行顺序与常见资源释放模式
//   2. 避开 defer 参数求值时机、循环中滥用 defer 的两大经典陷阱
//   3. 理解 defer 如何读写“命名返回值”
//   4. 掌握 panic 与 recover 的正确使用边界（正常业务请返回 error）
//
// 运行方式：
//   go run ./lessons/08_defer_panic_recover
// ============================================================================

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("=== 1. defer 的 LIFO 后进先出顺序 ===")
	demoDeferOrder()

	fmt.Println("\n=== 2. defer 参数求值时机陷阱 ===")
	demoDeferArgEvaluation()

	fmt.Println("\n=== 3. defer 修改命名返回值 ===")
	fmt.Println("unnamedReturn() =", unnamedReturn()) // -> 输出: 10
	fmt.Println("namedReturn()   =", namedReturn())   // -> 输出: 11

	fmt.Println("\n=== 4. 资源释放标准范式 ===")
	demoResourceCleanup()

	fmt.Println("\n=== 5. panic 与 recover 异常兜底 ===")
	demoPanicRecover()
}

func demoDeferOrder() {
	// [原理] defer 会把函数调用压入当前 goroutine 的栈中，
	// 当外层函数 return（或 panic）前，按“后进先出（LIFO）”顺序依次执行。
	defer fmt.Println("第 1 个注册的 defer（最后执行）")
	defer fmt.Println("第 2 个注册的 defer")
	defer fmt.Println("第 3 个注册的 defer（最先执行）")
	fmt.Println("函数主体代码先执行")
}

func demoDeferArgEvaluation() {
	x := 1
	// [避坑] defer 后面的函数“参数”在注册 defer 的那一刻就已经求值并固定了，不是在执行时求值！
	defer fmt.Println("注册时直接传参 x =", x) // 此时 x=1 已拷贝入栈

	// 如果想延迟读取最新值，应当使用闭包（匿名函数）引用变量 x
	defer func() {
		fmt.Println("闭包延迟读取最新 x =", x)
	}()

	x = 99
	fmt.Println("函数结束前 x =", x)
}

// [原理] return res 并非原子操作，实际分为两步：
//  1. 给返回值槽位赋值
//  2. 执行所有 defer
//  3. 真正返回调用方
func unnamedReturn() int {
	x := 10
	defer func() {
		x++ // 修改的是局部变量 x，此时匿名返回值槽位早已复制了 10，故不受影响
	}()
	return x
}

func namedReturn() (res int) {
	res = 10
	defer func() {
		res++ // 修改的是命名返回值 res 本身，所以最终返回 11！
	}()
	return res
}

func demoResourceCleanup() {
	// [最佳实践] 获取资源并检查 err 后，立刻紧跟 defer 关闭资源，成对出现不易遗漏！
	f, err := os.CreateTemp("", "go_learn_*.txt")
	if err != nil {
		fmt.Println("创建临时文件失败:", err)
		return
	}
	// 记得清理测试临时文件并关闭句柄
	defer os.Remove(f.Name())
	defer f.Close()

	_, _ = f.WriteString("hello defer")
	fmt.Println("临时文件写入成功，即将由 defer 自动关闭并删除:", f.Name())

	// [避坑] 切勿在长循环中直接写 defer f.Close()，因为 defer 要等整个函数返回才执行，
	// 会导致大量文件句柄在循环期间无法释放！应把单次处理抽成子函数。
}

func riskyOperation(shouldPanic bool) (err error) {
	// [语法] recover() 必须在 defer 函数内部“直接调用”才有效，用于捕获当前 goroutine 的 panic。
	defer func() {
		if r := recover(); r != nil {
			// 将 panic 转为普通 error 返回给上层（常用于 Web 框架中间件兜底，防止整个进程崩溃）
			err = fmt.Errorf("捕获到严重异常(已恢复): %v", r)
		}
	}()

	if shouldPanic {
		panic("数组越界或不可恢复的内部状态")
	}
	return nil
}

func demoPanicRecover() {
	if err := riskyOperation(true); err != nil {
		fmt.Println("主流程安然无恙，收到转换后的错误:", err)
	}
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. defer 按后进先出（LIFO）在函数返回前执行。
  2. defer 的参数在“注册时刻”立即求值；闭包内部读取变量则在“执行时刻”求值。
  3. 避免在 for 循环内直接 defer，应当封装成独立函数调用。
  4. Go 不把 panic 当作常规 try-catch 使用；可预见的错误必须返回 error（见下一课）。
  5. 下一课：lessons/09_error_handling（Go 哲学级特性：error 处理最佳实践）
================================================================================
*/
