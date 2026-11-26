package slicesx

// [练习 04] 切片过滤与安全切分
// 要求：
//  1. FilterEvens(nums []int) []int：过滤掉奇数，只保留偶数，保持原顺序（不修改原 nums）
//  2. SafeSubAppend(base []int, low, high, extra int) []int：
//     取 base[low:high] 并在末尾追加 extra，要求绝对不能修改原 base 中的元素！
func FilterEvens(nums []int) []int {
	// TODO: 请补全实现
	return nil
}

func SafeSubAppend(base []int, low, high, extra int) []int {
	// TODO: 提示：使用三下标全切片表达式 base[low:high:high] 或 slices.Clone
	sub := base[low:high]
	return append(sub, extra)
}
