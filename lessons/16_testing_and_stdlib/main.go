// ============================================================================
// 第 16 课：高频标准库（JSON / Time）与工程测试指南
// ============================================================================
// 学习目标：
//   1. 掌握 encoding/json 的结构体序列化（Marshal）、反序列化（Unmarshal）与常用 Tag
//   2. 掌握 time 包的“2006-01-02 15:04:05”魔法格式化模板及时间运算
//   3. 配合同目录 calc_test.go 学习 Go 原生单元测试与基准测试（Benchmark）
//
// 运行方式：
//   go run ./lessons/16_testing_and_stdlib
//   go test -v ./lessons/16_testing_and_stdlib
//   go test -bench=. ./lessons/16_testing_and_stdlib
// ============================================================================

package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// Add 是一个待测试的纯函数（供 calc_test.go 调用演示）
func Add(a, b int) int {
	return a + b
}

// ============================================================================
// 1. JSON 序列化常用 Tag
// ============================================================================

type Order struct {
	OrderID     string    `json:"order_id"`         // 指定 JSON 字段名
	AmountCents int64     `json:"amount_cents"`     // 金额用整数分，避免浮点精度问题
	Remark      string    `json:"remark,omitempty"` // [语法] omitempty：零值（空串）时不输出该字段
	SecretKey   string    `json:"-"`                // [语法] `-`：完全忽略该字段（常用于密码/密钥）
	CreatedAt   time.Time `json:"created_at"`       // time.Time 自动按 RFC3339 格式化
}

func main() {
	fmt.Println("=== 1. encoding/json 序列化与反序列化 ===")
	demoJSON()

	fmt.Println("\n=== 2. time 时间处理与魔法参考时间 ===")
	demoTime()

	fmt.Println("\n=== 3. 运行单元测试提示 ===")
	fmt.Println("Add(2, 3) =", Add(2, 3))
	fmt.Println("请在终端执行: go test -v ./lessons/16_testing_and_stdlib")
}

func demoJSON() {
	order := Order{
		OrderID:     "ORD-2026-001",
		AmountCents: 19990,
		Remark:      "", // 因为加了 omitempty，序列化后的 JSON 中不会出现 remark
		SecretKey:   "top-secret-token",
		CreatedAt:   time.Now(),
	}

	// [语法] 结构体 -> JSON 字节切片（MarshalIndent 可带缩进美化输出）
	bytes, err := json.MarshalIndent(order, "", "  ")
	if err != nil {
		fmt.Println("序列化失败:", err)
		return
	}
	fmt.Println("Marshal 结果:\n" + string(bytes))

	// [语法] JSON 字符串 -> 结构体（注意第二个参数必须传指针 &decoded！）
	rawJSON := `{"order_id":"ORD-999","amount_cents":8850,"remark":"加急"}`
	var decoded Order
	if err := json.Unmarshal([]byte(rawJSON), &decoded); err != nil {
		fmt.Println("反序列化失败:", err)
		return
	}
	fmt.Printf("Unmarshal 结果: %+v\n", decoded)
}

func demoTime() {
	now := time.Now()

	// [避坑/经典记忆] Go 的时间格式化不用 YYYY-MM-DD，而是用 Go 诞生参考时间：
	//   "2006-01-02 15:04:05" （记忆口诀：2006年 1月 2日 3点(15时) 4分 5秒 -> 1 2 3 4 5 6！）
	fmt.Println("标准格式化:", now.Format("2006-01-02 15:04:05"))
	fmt.Println("仅日期格式:", now.Format(time.DateOnly))  // Go 1.20+ 内置常量 "2006-01-02"
	fmt.Println("日期+时间: ", now.Format(time.DateTime)) // Go 1.20+ 内置常量 "2006-01-02 15:04:05"

	// 时间解析（注意默认 Parse 是 UTC 时区，本地时区应使用 time.ParseInLocation）
	parsed, err := time.ParseInLocation(time.DateTime, "2026-11-26 21:30:00", time.Local)
	if err == nil {
		// 时间加减：Add 与 Sub
		later := parsed.Add(2 * time.Hour)
		diff := later.Sub(parsed)
		fmt.Printf("加 2 小时后: %s, 时间差: %v\n", later.Format(time.DateTime), diff)
	}
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. JSON 序列化字段必须首字母大写导出，用 `json:"name,omitempty"` 和 `json:"-"` 精细控制。
  2. 时间模板记住 "2006-01-02 15:04:05" 或直接用标准库常量 time.DateTime / time.DateOnly。
  3. 测试文件必须以 `_test.go` 结尾，测试函数以 `TestXxx(t *testing.T)` 开头。
  4. 已完成并发与工程化核心课程。下一课补充现代标准库特性，最后用 TaskHub 完成综合实战。
================================================================================
*/
