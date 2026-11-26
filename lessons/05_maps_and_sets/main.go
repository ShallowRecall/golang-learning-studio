// ============================================================================
// 第 05 课：映射（Map）与集合（Set）模式
// ============================================================================
// 学习目标：
//   1. 掌握 map[K]V 的初始化、增删改查与“comma-ok”判存写法
//   2. 避开 nil map 写入 panic、并发读写 panic 两大高频故障
//   3. 理解 map 遍历无序的设计哲学与有序遍历方法
//   4. 掌握用 map[T]struct{} 实现零内存开销的 Set 集合及 maps 标准库
//
// 运行方式：
//   go run ./lessons/05_maps_and_sets
// ============================================================================

package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	fmt.Println("=== 1. map 创建与基本操作 ===")
	demoMapCRUD()

	fmt.Println("\n=== 2. nil map 陷阱（读可以，写必崩溃） ===")
	demoNilMapTrap()

	fmt.Println("\n=== 3. map 遍历的无序性与有序输出 ===")
	demoMapIteration()

	fmt.Println("\n=== 4. Set 集合模式（struct{} 零字节）与 maps 标准库 ===")
	demoSetAndMapsPkg()
}

func demoMapCRUD() {
	// [语法] 键类型 K 必须是可比较类型（comparable，如 string/int/bool/指针/可比较结构体），
	// 切片、map、函数不能作为 map 的 Key。

	// 方式 1：make 预分配容量（推荐，减少哈希表扩容 rehashing）
	scores := make(map[string]int, 4)
	scores["Alice"] = 95
	scores["Bob"] = 82

	// 方式 2：字面量初始化
	ports := map[string]int{
		"http":  80,
		"https": 443,
	}

	// [语法] 查询不存在的 key 不会报错，而是返回 value 的零值！
	fmt.Println("不存在的 Charlie 分数（零值）:", scores["Charlie"]) // -> 输出: 0

	// [最佳实践] 使用 comma-ok 惯用法区分“键不存在”还是“值本身就是 0”
	if val, ok := scores["Charlie"]; ok {
		fmt.Println("Charlie 存在，分数:", val)
	} else {
		fmt.Println("Charlie 不存在，拿到的是零值:", val)
	}

	// [语法] 删除键值对（若 key 不存在，delete 是安全的空操作，不会 panic）
	delete(ports, "http")
	delete(ports, "ssh") // 安全
	fmt.Println("删除后的 ports:", ports)
}

func demoNilMapTrap() {
	// [避坑] 只声明未初始化的 map 是 nil map
	var m map[string]int
	fmt.Println("m == nil:", m == nil, "读取不存在键:", m["k"]) // 读 nil map 返回零值，不报错

	// 下面这行如果取消注释，运行时会直接崩溃：panic: assignment to entry in nil map
	// m["k"] = 1

	// [最佳实践] 写之前必须用 make(...) 或字面量 map[string]int{} 初始化！
	m = make(map[string]int)
	m["k"] = 1
	fmt.Println("初始化后写入成功:", m)
}

func demoMapIteration() {
	m := map[string]int{"c": 3, "a": 1, "b": 2}

	// [原理] Go 运行时故意在每次 range map 时随机化起始桶，
	// 防止开发者依赖特定遍历顺序写出脆弱的代码！
	fmt.Print("直接遍历（每次运行顺序可能不同）: ")
	for k, v := range m {
		fmt.Printf("%s=%d ", k, v)
	}
	fmt.Println()

	// [最佳实践] 需要确定性顺序时：先提取 key 排序，再按键取值
	keys := slices.Sorted(maps.Keys(m)) // Go 1.23+ maps.Keys + slices.Sorted
	fmt.Print("排序后确定性遍历: ")
	for _, k := range keys {
		fmt.Printf("%s=%d ", k, m[k])
	}
	fmt.Println()
}

func demoSetAndMapsPkg() {
	// [最佳实践] Go 没有内置 Set，标准惯用法是 map[T]struct{}
	// [原理] 空结构体 struct{} 不占用任何内存（0 bytes），比 map[T]bool 更省空间！
	seen := make(map[string]struct{})
	items := []string{"go", "rust", "go", "python", "rust"}

	var unique []string
	for _, item := range items {
		if _, exists := seen[item]; !exists {
			seen[item] = struct{}{} // 第一个 {} 是类型，第二个 {} 是实例化值
			unique = append(unique, item)
		}
	}
	fmt.Println("去重结果:", unique)

	// [语法] Go 1.21+ maps 标准库：Equal, Clone, Copy
	m1 := map[string]int{"x": 1, "y": 2}
	m2 := maps.Clone(m1)
	fmt.Println("m1 == m2 ?", maps.Equal(m1, m2)) // -> 输出: true

	// [注意] map 不是并发安全的！多协程同时读写 map 会触发 fatal error（无法 recover）。
	// 并发场景请使用 sync.Mutex 或 sync.Map（见第 15 课）。
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. nil map 可读不可写，写入前必须 make(...) 或字面量初始化。
  2. 判断键是否存在用 v, ok := m[k]（comma-ok 惯用法）。
  3. map 遍历顺序有意随机化；有序遍历需先对 key 排序。
  4. Set 集合用 map[T]struct{}，因为 struct{} 占 0 字节。
  5. 下一课：lessons/06_pointers_and_memory（指针、值传递本质与逃逸概念）
================================================================================
*/
