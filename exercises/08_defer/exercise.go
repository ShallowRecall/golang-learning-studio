package deferx

import "fmt"

// [练习 08] 利用 defer 修改命名返回值 & recover 捕获 panic
// 要求：
//  1. SafeExecute(fn func()) (err error)：
//     调用 fn()；如果 fn 发生 panic，使用 defer + recover 捕获并转为非空 error 返回；不 panic 返回 nil
//  2. DoubleByDefer(x int) (res int)：
//     先将 res = x，再注册一个 defer 使最终返回的 res 翻倍 (res * 2)
func SafeExecute(fn func()) (err error) {
	// TODO: 请在 defer 中调用 recover()，若 r != nil 则设置 err = fmt.Errorf("recovered: %v", r)
	_ = fmt.Sprintf
	fn()
	return nil
}

func DoubleByDefer(x int) (res int) {
	res = x
	// TODO: 使用 defer 修改命名返回值 res = res * 2
	return res
}
