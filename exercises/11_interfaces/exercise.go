package interfacesx

import "fmt"

// [练习 11] 实现 fmt.Stringer 接口 & 修复 typed-nil 陷阱
// 要求：
//  1. 为 Book 实现 String() string，返回格式如 "《Go编程》- Recall"
//  2. 修复 CheckPositive(n int) error：n <= 0 时返回 &CheckErr{...}，n > 0 时必须返回真正的 nil 接口！
type Book struct {
	Title  string
	Author string
}

func (b Book) String() string {
	// TODO: 返回格式化的书名与作者，例如 fmt.Sprintf("《%s》- %s", b.Title, b.Author)
	_ = fmt.Sprintf
	return ""
}

type CheckErr struct{ Msg string }

func (e *CheckErr) Error() string { return e.Msg }

func CheckPositive(n int) error {
	var err *CheckErr
	if n <= 0 {
		err = &CheckErr{Msg: "must be positive"}
		return err
	}
	// TODO: 修复下面的 typed-nil 陷阱（当前返回 err 会导致 err != nil 为 true！）
	return err
}
