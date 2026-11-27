// ============================================================================
// 第 06 课：指针（Pointer）与 Go 的内存传递语义
// ============================================================================
// 学习目标：
//   1. 掌握取址符 & 与解引用符 * 的基本语法
//   2. 理解 Go“一切皆值传递”的本质（包括指针本身也是按值拷贝地址）
//   3. 区分 new(T) 与 &T{}，并养成解引用前判 nil 的安全习惯
//   4. 理解什么时候该传指针、什么时候该传值（避免过度使用指针）
//
// 运行方式：
//   go run ./lessons/06_pointers_and_memory
// ============================================================================

package main

import "fmt"

type Counter struct {
	Value int
}

func main() {
	fmt.Println("=== 1. 指针基础：& 取址与 * 解引用 ===")
	demoPointerBasics()

	fmt.Println("\n=== 2. Go 一切皆值传递（对比值传参 vs 指针传参） ===")
	demoPassByValue()

	fmt.Println("\n=== 3. new(T) vs &T{} 与空指针检查 ===")
	demoNewAndNilSafety()
}

func demoPointerBasics() {
	x := 10
	// [语法] &x 获取变量 x 的内存地址，类型为 *int（指向 int 的指针）
	p := &x

	fmt.Printf("x 的值=%d, x 的地址=%p, 指针 p 的值=%p, p 的类型=%T\n", x, &x, p, p)

	// [语法] *p 表示“解引用”（读取或修改指针所指向内存的值）
	*p = 20
	fmt.Println("通过 *p 修改后，x =", x) // -> 输出: 20

	// [对比] 与 C/C++ 不同，Go 出于安全考虑，不支持指针算术（不能 p++ 或 p + 1）。
}

func incrementByValue(c Counter) {
	// c 是外部结构体的完整副本，修改 c 不会影响调用方
	c.Value++
}

func incrementByPointer(c *Counter) {
	// [原理] 这里拷贝的是指针地址（64 位平台通常 8 字节），通过该地址可直接修改外部原对象
	if c == nil {
		return
	}
	// [语法] Go 语法糖：结构体指针访问字段可直接写 c.Value，编译器自动转为 (*c).Value
	c.Value++
}

func demoPassByValue() {
	c := Counter{Value: 1}

	incrementByValue(c)
	fmt.Println("值传参后:", c.Value) // -> 输出: 1（未变）

	incrementByPointer(&c)
	fmt.Println("指针传参后:", c.Value) // -> 输出: 2（成功修改）

	// [原理] 为什么局部变量的指针可以安全返回给调用方？（与 C 不同，不会悬空指针！）
	// 因为 Go 编译器会做“逃逸分析（Escape Analysis）”：若发现变量地址被外部引用，
	// 会自动将该变量分配到堆（Heap）上并由 GC 回收，而不是栈（Stack）上销毁。
	ptr := createCounterOnHeap(100)
	fmt.Println("安全返回的指针对象:", ptr.Value)
}

func createCounterOnHeap(initVal int) *Counter {
	c := Counter{Value: initVal}
	return &c // 在 C 中这是危险的悬空指针；在 Go 中完全安全！
}

func demoNewAndNilSafety() {
	// [对比] new(T) vs &T{}
	// 1. new(int) 分配一个零值 int 并返回 *int
	p1 := new(int)
	*p1 = 42

	// 2. &Counter{Value: 5} 既能分配指针又能同时指定字段初始值（结构体开发更常用！）
	p2 := &Counter{Value: 5}
	fmt.Printf("*p1=%d, p2.Value=%d\n", *p1, p2.Value)

	// [避坑] 指针零值是 nil；解引用 nil 指针会触发 panic: runtime error: invalid memory address
	var nilPtr *Counter
	if nilPtr != nil {
		fmt.Println(nilPtr.Value)
	} else {
		fmt.Println("nilPtr 是 nil，已安全跳过解引用")
	}

	// [最佳实践] 何时使用指针？
	//   1. 函数需要修改调用方传入的变量状态
	//   2. 结构体非常大，避免每次传参产生大块内存拷贝
	//   3. 需要表达“字段可选 / 缺失”（如 JSON 中 *int 区分 0 与 null）
	//   注：slice / map / channel / string 本身内部已包含指针，通常直接按值传递即可，无需再加 *。
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. & 取地址（值 -> 指针），* 解引用（指针 -> 值）。
  2. Go 不支持指针加减运算；返回局部变量地址由逃逸分析自动保驾护航，完全安全。
  3. 结构体指针访问字段可直接写 p.Field（无需 (*p).Field）。
  4. slice / map / channel 直接按值传参即可，通常不要写成 *[]T 或 *map[K]V。
  5. 下一课：lessons/07_functions_and_closures（多返回值、可变参数与闭包）
================================================================================
*/
