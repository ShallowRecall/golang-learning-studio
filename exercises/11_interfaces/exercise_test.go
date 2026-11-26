package interfacesx

import (
	"fmt"
	"testing"
)

func TestBookStringerAndTypedNil(t *testing.T) {
	b := Book{Title: "Go编程", Author: "Recall"}
	var s fmt.Stringer = b
	if got := s.String(); got != "《Go编程》- Recall" {
		t.Errorf("Book.String() = %q; 期望 %q", got, "《Go编程》- Recall")
	}

	if err := CheckPositive(10); err != nil {
		t.Errorf("CheckPositive(10) 返回了非 nil 接口 (%T): 触发了 typed-nil 陷阱！", err)
	}
	if err := CheckPositive(0); err == nil {
		t.Errorf("CheckPositive(0) 期望返回错误")
	}
}
