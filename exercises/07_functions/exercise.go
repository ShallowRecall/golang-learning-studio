package functionsx

// [练习 07] 闭包与高阶函数
// 要求：
//  1. MakeAccumulator(initVal int) func(int) int：
//     返回一个闭包，每次传入 delta 时累加到内部状态并返回最新总和
//  2. FilterInts(nums []int, pred func(int) bool) []int：
//     返回所有满足 pred(n) == true 的元素
func MakeAccumulator(initVal int) func(int) int {
	// TODO: 请补全实现
	return func(delta int) int {
		return initVal
	}
}

func FilterInts(nums []int, pred func(int) bool) []int {
	// TODO: 请补全实现
	return nil
}
