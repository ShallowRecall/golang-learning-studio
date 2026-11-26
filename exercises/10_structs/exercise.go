package structsx

import "errors"

// [练习 10] 结构体方法与状态校验
// 要求：
//
//	实现 BankAccount 的 Withdraw(amount float64) error：
//	- 若 amount <= 0，返回错误
//	- 若 amount > a.Balance，返回错误（且不能扣减余额）
//	- 否则扣减 a.Balance 并返回 nil
type BankAccount struct {
	Owner   string
	Balance float64
}

var ErrInvalidAmount = errors.New("invalid amount")
var ErrInsufficientFunds = errors.New("insufficient funds")

func (a *BankAccount) Withdraw(amount float64) error {
	// TODO: 请补全实现
	return nil
}
