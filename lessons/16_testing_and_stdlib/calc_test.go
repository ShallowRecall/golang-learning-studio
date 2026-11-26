// ============================================================================
// 第 16 课（测试文件）：表格驱动单元测试（Table-Driven Tests）与基准测试
// ============================================================================
// [语法] Go 原生内置测试框架，无需第三方库：
//   1. 测试文件名必须以 `_test.go` 结尾（编译正式二进制文件时会自动忽略）。
//   2. 单元测试函数必须以 `Test` 开头，参数为 `t *testing.T`。
//   3. 基准测试函数必须以 `Benchmark` 开头，参数为 `b *testing.B`。
//
// 运行命令：
//   go test -v ./lessons/16_testing_and_stdlib
//   go test -bench=. -benchmem ./lessons/16_testing_and_stdlib
// ============================================================================

package main

import "testing"

// [最佳实践] 表格驱动测试（Table-Driven Test）：Go 社区最推崇的单元测试写法
func TestAdd(t *testing.T) {
	// 定义测试用例表
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{name: "正数相加", a: 2, b: 3, want: 5},
		{name: "包含零值", a: 0, b: 7, want: 7},
		{name: "负数相加", a: -4, b: -6, want: -10},
	}

	for _, tc := range tests {
		// [语法] t.Run 启动子测试，失败时能精确定位到具体哪一条 case 挂了
		t.Run(tc.name, func(t *testing.T) {
			got := Add(tc.a, tc.b)
			if got != tc.want {
				t.Errorf("Add(%d, %d) = %d; 期望 %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// 基准测试（性能压测）：运行 `go test -bench=. ./lessons/16_testing_and_stdlib`
func BenchmarkAdd(b *testing.B) {
	// [语法] Go 1.24+ 推荐使用 b.Loop() 控制基准测试循环（自动防止编译器优化并精准计时）
	for b.Loop() {
		_ = Add(123, 456)
	}
}
