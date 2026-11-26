package packagesx

import "goWorkSpace/lessons/13_packages_and_visibility/helper"

// [练习 13] 跨包调用与封装练习
// 要求：
//
//	实现 CreateAndTopUp(owner string, initBal, addAmount int) int：
//	1. 调用 helper.NewWallet(owner, initBal) 创建钱包
//	2. 调用 w.Add(addAmount) 充值
//	3. 返回 w.Balance() 余额
func CreateAndTopUp(owner string, initBal, addAmount int) int {
	// TODO: 请使用导入的 helper 包补全实现
	_ = helper.DefaultRate
	return 0
}
