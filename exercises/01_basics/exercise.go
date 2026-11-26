package basics

// [练习 01] 使用 iota 定义星期枚举，从 Monday = 1 开始递增到 Sunday = 7。
// 要求：
//  1. Monday = 1, Tuesday = 2, ..., Sunday = 7
//  2. 实现 SwapInts(a, b int) (int, int)，不使用临时变量返回交换后的两个整数
const (
	// TODO: 请修改下面的 iota 定义，使 Monday = 1 ... Sunday = 7（提示：用 _ = iota 跳过 0 或 Monday = iota + 1）
	Monday = iota
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

// SwapInts 返回交换顺序后的两个整数
func SwapInts(a, b int) (int, int) {
	// TODO: 请返回交换后的 b, a
	return a, b
}
