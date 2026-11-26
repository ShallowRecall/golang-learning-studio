// ============================================================================
// 第 09 课：错误处理哲学（error 接口、包装、Is / As / Join）
// ============================================================================
// 学习目标：
//   1. 理解 Go 内置 error 接口的极简设计：type error interface { Error() string }
//   2. 掌握哨兵错误（Sentinel Error）与自定义结构化错误类型
//   3. 掌握 fmt.Errorf("%w", err) 错误链包装与 errors.Is / errors.As 判别
//   4. 掌握 errors.Join 聚合多个并发/批处理错误
//
// 运行方式：
//   go run ./lessons/09_error_handling
// ============================================================================

package main

import (
	"errors"
	"fmt"
)

// ============================================================================
// 1. 哨兵错误（Sentinel Error）：预定义的包级公开错误值
// ============================================================================

// [最佳实践] 哨兵错误命名统一以 Err 开头，供调用方用 errors.Is 精确比对。
var (
	ErrUserNotFound = errors.New("用户不存在")
	ErrPermission   = errors.New("权限不足")
)

// ============================================================================
// 2. 自定义错误类型：携带业务错误码、字段名等上下文信息
// ============================================================================

type ValidationError struct {
	Field   string
	Message string
}

// [语法] 只要实现了 Error() string 方法，就自动实现了内置 error 接口！
func (e *ValidationError) Error() string {
	return fmt.Sprintf("参数校验失败 [字段=%s]: %s", e.Field, e.Message)
}

func main() {
	fmt.Println("=== 1. 错误包装 (%w) 与 errors.Is ===")
	demoWrappingAndIs()

	fmt.Println("\n=== 2. 自定义错误与 errors.As ===")
	demoCustomErrorAndAs()

	fmt.Println("\n=== 3. errors.Join 合并多个错误 ===")
	demoErrorsJoin()
}

func queryUserFromDB(id int) error {
	if id <= 0 {
		return &ValidationError{Field: "id", Message: "必须大于 0"}
	}
	if id == 404 {
		return ErrUserNotFound
	}
	return nil
}

func getUserProfile(id int) error {
	if err := queryUserFromDB(id); err != nil {
		// [最佳实践] 使用 %w 包装底层错误，既附加上下文信息，又保留原始错误链！
		// [对比] %v 只能格式化字符串，会丢失底层错误链（导致 errors.Is / As 失效）。
		return fmt.Errorf("getUserProfile(id=%d): %w", id, err)
	}
	return nil
}

func demoWrappingAndIs() {
	err := getUserProfile(404)
	fmt.Println("完整错误链信息:", err)

	// [避坑] 不要用 err == ErrUserNotFound 判断，因为错误被 %w 包装过！
	fmt.Println("直接 == 判断:", err == ErrUserNotFound) // -> 输出: false !!

	// [最佳实践] 永远使用 errors.Is 穿透整条错误链匹配目标错误值
	if errors.Is(err, ErrUserNotFound) {
		fmt.Println("errors.Is 成功识别底层是 ErrUserNotFound（可返回 HTTP 404）")
	}
}

func demoCustomErrorAndAs() {
	err := getUserProfile(-1)
	fmt.Println("完整错误链信息:", err)

	// [最佳实践] 当需要提取自定义错误结构体中的字段时，使用 errors.As
	var valErr *ValidationError
	if errors.As(err, &valErr) {
		fmt.Printf("errors.As 提取细节 -> Field=%q, Message=%q\n", valErr.Field, valErr.Message)
	}
}

func demoErrorsJoin() {
	// [语法] Go 1.20+ errors.Join 可将多个独立错误合并为单一 error，
	// 且合并后的 error 依然支持 errors.Is 和 errors.As 逐个匹配！
	err1 := errors.New("连接 Redis 超时")
	err2 := ErrPermission
	var err3 error = nil // Join 会自动忽略 nil

	combined := errors.Join(err1, err2, err3)
	fmt.Println("聚合错误:\n" + combined.Error())
	fmt.Println("是否包含 ErrPermission:", errors.Is(combined, ErrPermission))
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. Go 用显式返回值 error 处理错误（Errors are values），让控制流清晰可见。
  2. 向上传递错误时用 fmt.Errorf("操作上下文: %w", err) 保留错误链；勿用 %v。
  3. 判断是否等于某个预定义错误用 errors.Is(err, ErrXxx)；提取自定义错误类型用 errors.As(err, &target)。
  4. 错误信息习惯小写开头、末尾不加标点（因为会被多层包装拼接）。
  5. 下一课：lessons/10_structs_and_methods（结构体、方法、值/指针接收者与组合）
================================================================================
*/
