package moderngo

import (
	"iter"
	"os"
)

// [练习 17] Go 1.23~1.27 现代新特性
// 要求：
//  1. FilterSeq[T any](items []T, pred func(T) bool) iter.Seq[T]：
//     返回一个 iter.Seq[T] 懒加载迭代器，只产出满足 pred(item) == true 的元素；
//     注意：当 yield(item) 返回 false 时必须立刻 return 停止迭代！
//  2. SafeReadUnderRoot(dir, relPath string) (string, error)：
//     使用 os.OpenRoot(dir) 安全读取 relPath 文件内容（记住 defer root.Close()），
//     从而自动拦截类似 "../secret.txt" 的路径穿越攻击。
func FilterSeq[T any](items []T, pred func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		// TODO: 遍历 items，若 pred(v) 为真则调用 yield(v)；若 !yield(v) 则 return
		_ = items
		_ = pred
		_ = yield
	}
}

func SafeReadUnderRoot(dir, relPath string) (string, error) {
	// TODO: 使用 os.OpenRoot(dir) 打开目录并读取 relPath，注意处理错误与 defer root.Close()
	_ = os.OpenRoot
	return "", nil
}
