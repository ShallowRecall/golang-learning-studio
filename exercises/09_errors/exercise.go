package errorsx

import (
	"errors"
	"fmt"
)

// [练习 09] 自定义错误、%w 包装与 errors.As 提取
// 要求：
//  1. 为 HTTPError 实现 error 接口：Error() string 返回如 "HTTP 404: not found"
//  2. WrapHTTPError(code int, msg string) error：使用 %w 包装一个 *HTTPError 并附上操作上下文
//  3. ExtractStatusCode(err error) (int, bool)：使用 errors.As 提取状态码
type HTTPError struct {
	StatusCode int
	Msg        string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Msg)
}

func WrapHTTPError(code int, msg string) error {
	// TODO: 使用 fmt.Errorf("request failed: %w", &HTTPError{...}) 包装
	_ = errors.New
	return nil
}

func ExtractStatusCode(err error) (int, bool) {
	// TODO: 使用 var he *HTTPError; errors.As(err, &he) 提取
	return 0, false
}
