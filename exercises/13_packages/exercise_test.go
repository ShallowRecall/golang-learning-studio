package packagesx

import "testing"

func TestCreateAndTopUp(t *testing.T) {
	if got := CreateAndTopUp("Recall", 100, 50); got != 150 {
		t.Errorf("CreateAndTopUp = %d; 期望 150", got)
	}
	// 负数充值应被 helper.sanitizeAmount 拦截为 +0
	if got := CreateAndTopUp("Recall", 100, -50); got != 100 {
		t.Errorf("CreateAndTopUp(负数) = %d; 期望 100", got)
	}
}
