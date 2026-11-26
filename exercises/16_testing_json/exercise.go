package stdlibx

import (
	"encoding/json"
	"time"
)

// [练习 16] JSON Tag 与时间解析
// 要求：
//  1. 给 UserProfile 补充正确 JSON Tag：Name -> "name", Bio -> "bio,omitempty", Token -> "-"
//  2. 实现 FormatDateOnly(dateTimeStr string) (string, error)：
//     将 "2026-11-26 21:30:00" 解析为 time.Time，并格式化返回纯日期 "2026-11-26"
type UserProfile struct {
	Name  string // TODO: 加上 `json:"name"`
	Bio   string // TODO: 加上 `json:"bio,omitempty"`
	Token string // TODO: 加上 `json:"-"`
}

func EncodeProfile(p UserProfile) (string, error) {
	b, err := json.Marshal(p)
	return string(b), err
}

func FormatDateOnly(dateTimeStr string) (string, error) {
	// TODO: 使用 time.Parse(time.DateTime, dateTimeStr) 解析，再用 t.Format(time.DateOnly) 返回
	_ = time.DateTime
	return "", nil
}
