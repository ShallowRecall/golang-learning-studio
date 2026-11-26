package channelsx

// [练习 14] Worker Pool 并发平方计算
// 要求：
//
//	实现 ConcurrentSquares(nums []int) int：
//	启动协程计算每个数字的平方并发送到 channel，最后汇总所有平方和返回。
func ConcurrentSquares(nums []int) int {
	// TODO: 创建一个缓冲 channel ch := make(chan int, len(nums))，
	// 对每个 n 启动 goroutine 发送 n*n，最后接收 len(nums) 次并求和。
	return 0
}
