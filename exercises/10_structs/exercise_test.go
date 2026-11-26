package structsx

import (
	"errors"
	"testing"
)

func TestBankAccountWithdraw(t *testing.T) {
	acc := &BankAccount{Owner: "Alice", Balance: 100}
	if err := acc.Withdraw(40); err != nil || acc.Balance != 60 {
		t.Errorf("正常取款失败: err=%v, Balance=%.1f", err, acc.Balance)
	}
	if err := acc.Withdraw(200); !errors.Is(err, ErrInsufficientFunds) || acc.Balance != 60 {
		t.Errorf("超额取款应返回 ErrInsufficientFunds 且不改余额: err=%v, Balance=%.1f", err, acc.Balance)
	}
	if err := acc.Withdraw(-5); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("负数取款应返回 ErrInvalidAmount: err=%v", err)
	}
}
