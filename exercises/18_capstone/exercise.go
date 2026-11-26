package capstone

import (
	"context"
)

// [练习 18] 综合压轴：实现受控并发的有序批处理 Worker Pool
// 要求：
//  1. 使用不超过 workers 个并发 Goroutine 处理 jobs 中的每个任务（若 workers <= 0，按 1 处理）
//  2. 返回切片 results 的长度与元素顺序必须与输入 jobs 严格一一对应（按原始下标填入 results[idx]）
//  3. 只要任意任务返回非 nil error，或传入的 ctx 被取消/超时：
//     - 尽快通过子 context 取消尚未完成的其余任务
//     - 等待全部 worker 协程优雅退出后再返回第一个遇到的错误（无协程泄漏、无 -race 数据竞争！）
func BatchExecute(
	ctx context.Context,
	workers int,
	jobs []string,
	fn func(ctx context.Context, job string) (string, error),
) ([]string, error) {
	// TODO: 结合 context.WithCancel / chan / sync.WaitGroup 实现并发安全、顺序保真的批处理
	_ = ctx
	_ = workers
	_ = jobs
	_ = fn
	return nil, nil
}
