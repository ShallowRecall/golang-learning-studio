// ============================================================================
// 第 02 课：基础数据类型、零值、类型转换与字符串（byte vs rune）
// ============================================================================
// 学习目标：
//   1. 掌握 Go 的整数、浮点、布尔等基础类型及默认零值
//   2. 理解 Go“无隐式类型转换”的强类型约束
//   3. 彻底分清 string、byte (uint8) 与 rune (int32) 的区别，避免中文乱码
//   4. 掌握 strings 和 strconv 标准库的常用操作
//
// 运行方式：
//   go run ./lessons/02_data_types_and_strings
// ============================================================================

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

func main() {
	fmt.Println("=== 1. 基础数据类型与零值 ===")
	demoBasicTypesAndZeroValues()

	fmt.Println("\n=== 2. 强类型约束：必须显式转换 ===")
	demoTypeConversion()

	fmt.Println("\n=== 3. 字符串、byte 与 rune（中文处理关键） ===")
	demoStringByteRune()

	fmt.Println("\n=== 4. strings 与 strconv 常用操作 ===")
	demoStringsAndStrconv()
}

func demoBasicTypesAndZeroValues() {
	// [语法] 整数类型：
	//   有符号：int8, int16, int32, int64, int（随平台 32/64 位，日常首选 int）
	//   无符号：uint8, uint16, uint32, uint64, uint, uintptr
	// [语法] 浮点类型：float32, float64（默认推导为 float64，精度更高）
	// [语法] 复数类型：complex64, complex128
	var (
		i int
		f float64
		b bool
		s string
	)

	// [原理] Go 中不存在“未初始化垃圾值”，所有变量在分配内存时都会被自动清零。
	fmt.Printf("零值 -> int:%d, float64:%v, bool:%v, string:%q\n", i, f, b, s)
	// -> 输出: 零值 -> int:0, float64:0, bool:false, string:""

	// [语法] 大数字可以用下划线 _ 分隔提高可读性（Go 1.13+）
	population := 1_400_000_000
	hexVal := 0xFF_EC
	binVal := 0b1010_0101
	fmt.Printf("字面量 -> dec=%d, hex=%d, bin=%d, MaxInt64=%d\n",
		population, hexVal, binVal, math.MaxInt64)
}

func demoTypeConversion() {
	var a int = 42
	var b int64 = 100

	// [避坑] Go 是强类型语言，不支持任何隐式类型转换！
	// 下面这行会直接编译报错：invalid operation: a + b (mismatched types int and int64)
	// sum := a + b

	// [语法] 必须使用 T(value) 进行显式转换：
	sum := int64(a) + b
	ratio := float64(a) / float64(b) // 若直接 a / b 是整数除法，结果为 0

	fmt.Printf("sum=%d, ratio=%.2f\n", sum, ratio)
	// -> 输出: sum=142, ratio=0.42

	// [避坑] string(65) 会把整数当作 Unicode 码点转成字符 "A"，而不是 "65"（go vet 会直接警告此写法）！
	// 若确实需要将码点转为字符，应显式写成 string(rune(65))；数字转字符串请使用 strconv.Itoa(65)！
	fmt.Println("string(rune(65)) =", string(rune(65))) // -> 输出: A
	fmt.Println("strconv.Itoa(65) =", strconv.Itoa(65)) // -> 输出: 65
}

func demoStringByteRune() {
	// [原理] Go 的 string 本质上是只读的 UTF-8 字节切片（不可直接修改 s[0] = 'x'）。
	// 1. byte 是 uint8 的别名，代表 1 个 UTF-8 字节（英文占 1 字节，中文通常占 3 字节）。
	// 2. rune 是 int32 的别名，代表 1 个 Unicode 码点（无论中英文，1 个字符就是 1 个 rune）。

	text := "Go语言"

	// [避坑] len(string) 返回的是“字节数”，不是“字符数”！
	fmt.Println("字节长度 len(text) =", len(text))                     // -> 输出: 8 (2 + 3 + 3)
	fmt.Println("字符长度 RuneCount  =", utf8.RuneCountInString(text)) // -> 输出: 4

	// [对比] 按字节下标遍历 vs 按 rune 遍历：
	fmt.Print("按 byte 下标遍历（中文会乱码）: ")
	for i := 0; i < len(text); i++ {
		fmt.Printf("%x ", text[i])
	}
	fmt.Println()

	fmt.Print("按 for range 遍历（自动按 rune 解码）: ")
	for idx, r := range text {
		// idx 是该字符在 UTF-8 中的起始字节偏移，r 的类型是 rune
		fmt.Printf("[%d:%c] ", idx, r)
	}
	fmt.Println()
	// -> 输出: [0:G] [1:o] [2:语] [5:言]

	// [最佳实践] 需要按“字符下标”切片或修改字符串时，先转为 []rune
	runes := []rune(text)
	runes[2] = '编'
	runes[3] = '程'
	fmt.Println("修改字符后:", string(runes)) // -> 输出: Go编程

	// [语法] 反引号 `` 声明原始字符串（Raw String），内部不转义，可跨多行（适合 SQL / JSON / 正则）
	raw := `第一行\n不会换行
第二行 "双引号" 不用转义`
	fmt.Println(raw)
}

func demoStringsAndStrconv() {
	// strings 常用函数
	s := "  Go,Rust,Python  "
	trimmed := strings.TrimSpace(s)
	parts := strings.Split(trimmed, ",")
	joined := strings.Join(parts, " | ")
	fmt.Printf("Split+Join: %v -> %s (包含Go? %v)\n",
		parts, joined, strings.Contains(joined, "Go"))

	// [最佳实践] 循环拼接大量字符串时，用 strings.Builder 避免频繁内存分配
	var sb strings.Builder
	for i := range 3 {
		sb.WriteString(fmt.Sprintf("item%d ", i))
	}
	fmt.Println("Builder 结果:", sb.String())

	// strconv：字符串与数值互转
	numStr := "123"
	num, err := strconv.Atoi(numStr) // 字符串 -> int
	if err != nil {
		fmt.Println("解析失败:", err)
	}
	fVal, _ := strconv.ParseFloat("3.14", 64) // 字符串 -> float64
	boolStr := strconv.FormatBool(true)       // bool -> 字符串
	fmt.Printf("strconv: num=%d, float=%.2f, boolStr=%q\n", num, fVal, boolStr)
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. 强类型：不同类型之间（哪怕 int 和 int64）必须显式转换 T(x)。
  2. 字符串不可变：底层是 UTF-8 只读字节序列。
  3. len(s) 是字节数；统计中文字符数用 utf8.RuneCountInString(s) 或 len([]rune(s))。
  4. 数字转字符串用 strconv.Itoa(n)，不要用 string(n)。
  5. 下一课：lessons/03_control_flow（if、for 各种形态、switch）
================================================================================
*/
