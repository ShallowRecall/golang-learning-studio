package errorsx

import "testing"

func TestWrapAndExtractHTTP(t *testing.T) {
	err := WrapHTTPError(404, "not found")
	if err == nil {
		t.Fatal("WrapHTTPError 返回了 nil")
	}
	code, ok := ExtractStatusCode(err)
	if !ok || code != 404 {
		t.Errorf("ExtractStatusCode = (%d, %v); 期望 (404, true)", code, ok)
	}
}
