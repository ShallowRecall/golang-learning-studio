// ============================================================================
// 第 04 课：数组（Array）与切片（Slice）—— 最重要的数据结构
// ============================================================================
// 学习目标：
//   1. 理解数组 [N]T 的值语义及与切片 []T 的本质区别
//   2. 掌握切片底层三元组（指针 ptr、长度 len、容量 cap）与 append 扩容机制
//   3. 避开切片共享底层数组导致的“数据串改”经典陷阱（使用全切片表达式 s[a:b:c]）
//   4. 掌握 nil 切片 vs 空切片、copy() 以及标准库 slices 包
//
// 运行方式：
//   go run ./lessons/04_arrays_and_slices
// ============================================================================

package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println("=== 1. 数组：固定长度且是值类型 ===")
	demoArrays()

	fmt.Println("\n=== 2. 切片创建与底层三元组（len / cap） ===")
	demoSliceBasics()

	fmt.Println("\n=== 3. append 扩容与底层数组共享陷阱 ===")
	demoAppendAndSharedBackingTrap()

	fmt.Println("\n=== 4. nil 切片 vs 空切片、copy 与删除元素 ===")
	demoCopyNilAndDelete()
}

func demoArrays() {
	// [语法] 数组长度是类型的一部分！[3]int 和 [4]int 是完全不同的两种类型。
	var a [3]int = [3]int{1, 2, 3}
	b := [...]int{10, 20, 30} // [...] 让编译器自动数元素个数

	// [原理] Go 中数组是“值类型”，赋值或传参会拷贝整个数组，不会影响原数组！
	c := a
	c[0] = 999
	fmt.Println("原数组 a:", a)  // -> 输出: [1 2 3]（未受 c 影响）
	fmt.Println("拷贝 c:  ", c) // -> 输出: [999 2 3]
	fmt.Println("数组 b:  ", b)
}

func demoSliceBasics() {
	// [原理] 切片本质上是一个描述符结构（SliceHeader），64 位平台通常为 24 字节：
	//   struct SliceHeader {
	//       Data unsafe.Pointer // 指向底层连续数组的指针
	//       Len  int            // 当前元素个数：len(s)
	//       Cap  int            // 底层数组可用容量：cap(s)
	//   }

	// 方式 1：字面量创建
	s1 := []string{"Go", "Java", "Python"}

	// 方式 2：make([]T, len, cap) —— 已知大致容量时强烈推荐预分配，减少扩容拷贝！
	s2 := make([]int, 2, 5) // len=2 (全为零值 0), cap=5
	fmt.Printf("s1=%v (len=%d, cap=%d)\n", s1, len(s1), cap(s1))
	fmt.Printf("s2=%v (len=%d, cap=%d)\n", s2, len(s2), cap(s2))
}

func demoAppendAndSharedBackingTrap() {
	// 观察 append 扩容
	var nums []int
	prevCap := cap(nums)
	for i := range 10 {
		nums = append(nums, i)
		if cap(nums) != prevCap {
			fmt.Printf("扩容发生: len=%d, cap %d -> %d\n", len(nums), prevCap, cap(nums))
			prevCap = cap(nums)
		}
	}

	// [避坑] 切片切分（s[low:high]）不会复制底层数组，而是共用同一块内存！
	base := []int{1, 2, 3, 4, 5}
	sub := base[1:3] // 元素是 [2, 3]，len=2，但 cap=4（从索引 1 到底层数组末尾）!

	// 由于 cap(sub)=4 > len(sub)=2，此时 append 不会触发扩容，会直接覆盖 base[3]！
	sub = append(sub, 999)
	fmt.Println("被意外修改的 base:", base) // -> 输出: [1 2 3 999 5] !!
	fmt.Println("sub:", sub)          // -> 输出: [2 3 999]

	// [最佳实践] 使用三下标全切片表达式 s[low:high:max] 限制容量 (cap = max - low)
	// 让 sub2 的 len 和 cap 相等，一旦 append 就会分配新底层数组，绝不污染原切片！
	base2 := []int{1, 2, 3, 4, 5}
	sub2 := base2[1:3:3] // len=2, cap=3-1=2
	sub2 = append(sub2, 888)
	fmt.Println("安全隔离后的 base2:", base2) // -> 输出: [1 2 3 4 5]（安全！）
	fmt.Println("独立扩容后的 sub2: ", sub2)  // -> 输出: [2 3 888]
}

func demoCopyNilAndDelete() {
	// [对比] nil 切片 vs 空切片
	var nilSlice []int    // 未分配底层数组，nilSlice == nil 为 true；JSON 序列化为 null
	emptySlice := []int{} // 指向特殊零长地址，emptySlice == nil 为 false；JSON 序列化为 []
	fmt.Printf("nilSlice==nil: %v, emptySlice==nil: %v\n",
		nilSlice == nil, emptySlice == nil)

	// [最佳实践] 声明空切片推荐 var s []int（零值即可安全 append，无需预先 make）
	nilSlice = append(nilSlice, 100)
	fmt.Println("nil 切片可直接 append:", nilSlice)

	// [语法] copy(dst, src) 按 min(len(dst), len(src)) 复制元素，实现完全独立副本
	src := []int{10, 20, 30}
	dst := make([]int, len(src))
	copy(dst, src)
	dst[0] = 777
	fmt.Printf("copy 后互不影响: src=%v, dst=%v\n", src, dst)

	// [语法] Go 1.21+ 标准库 slices 包（替代手写排序、查找、删除、克隆）
	data := []int{30, 10, 40, 20}
	slices.Sort(data)
	fmt.Println("排序后:", data, "是否包含 20:", slices.Contains(data, 20))

	// 删除索引为 1 的元素 [10, 20, 30, 40] -> [10, 30, 40]
	data = slices.Delete(data, 1, 2)
	fmt.Println("slices.Delete 删除索引1后:", data)
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. 日常开发几乎全用切片 []T，数组 [N]T 仅用于固定长度内存布局（如哈希摘要 [32]byte）。
  2. 切片传参会拷贝切片头（64 位平台通常 24 字节），内部修改元素会反映到外部，但外部看不到内部 append 扩容。
  3. 必须使用 s = append(s, x) 接收返回值，因为扩容后底层数组指针会变。
  4. s[low:high:high] 只阻止 append 覆盖原数组；需要完全独立副本时用 slices.Clone(s)。
  5. 下一课：lessons/05_maps_and_sets（map、comma-ok、Set 模式与随机遍历）
================================================================================
*/
