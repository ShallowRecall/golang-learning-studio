package main

// LessonMeta 描述一节课对应的代码目录、文档和配套练习路径
type LessonMeta struct {
	ID           string   `json:"id"`
	Num          int      `json:"num"`
	Stage        string   `json:"stage"`
	Title        string   `json:"title"`
	LessonDir    string   `json:"lessonDir"`
	ExtraFiles   []string `json:"extraFiles,omitempty"`
	HasTest      bool     `json:"hasTest"`
	RecommendRac bool     `json:"recommendRace"`
	ExerciseDir  string   `json:"exerciseDir"`
	ExerciseStub string   `json:"-"`
}

// lessonsCatalog 定义全部 18 课与 18 个练习的映射清单（严格白名单，防止路径穿越）
var lessonsCatalog = []LessonMeta{
	{
		ID: "01", Num: 1, Stage: "阶段 1：基础语法与控制流",
		Title: "01. 程序结构、变量、常量(iota)与fmt", LessonDir: "lessons/01_basics_variables_constants",
		ExerciseDir: "exercises/01_basics",
		ExerciseStub: `package basics

// [练习 01] 使用 iota 定义星期枚举，从 Monday = 1 开始递增到 Sunday = 7。
// 要求：
//   1. Monday = 1, Tuesday = 2, ..., Sunday = 7
//   2. 实现 SwapInts(a, b int) (int, int)，不使用临时变量返回交换后的两个整数
const (
	// TODO: 请修改下面的 iota 定义，使 Monday = 1 ... Sunday = 7（提示：用 _ = iota 跳过 0 或 Monday = iota + 1）
	Monday = iota
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

// SwapInts 返回交换顺序后的两个整数
func SwapInts(a, b int) (int, int) {
	// TODO: 请返回交换后的 b, a
	return a, b
}
`,
	},
	{
		ID: "02", Num: 2, Stage: "阶段 1：基础语法与控制流",
		Title: "02. 基础数据类型、类型转换与 byte/rune", LessonDir: "lessons/02_data_types_and_strings",
		ExerciseDir: "exercises/02_strings",
		ExerciseStub: `package stringsx

// [练习 02] 中文字符安全反转
// 要求：
//   实现 ReverseString(s string) string，支持中英文混合（如 "Go语言" -> "言语oG"），不能乱码！
//   提示：先将 s 转为 []rune，再双指针首尾交换，最后转回 string。
func ReverseString(s string) string {
	// TODO: 请补全实现
	return s
}
`,
	},
	{
		ID: "03", Num: 3, Stage: "阶段 1：基础语法与控制流",
		Title: "03. 流程控制 (if / for / switch)", LessonDir: "lessons/03_control_flow",
		ExerciseDir: "exercises/03_control_flow",
		ExerciseStub: `package controlflow

// [练习 03] 用无表达式 switch 实现 FizzBuzz
// 要求：
//   - 若 n 同时是 3 和 5 的倍数，返回 "FizzBuzz"
//   - 若仅是 3 的倍数，返回 "Fizz"
//   - 若仅是 5 的倍数，返回 "Buzz"
//   - 其他情况返回数字本身的字符串（如 7 -> "7"，提示：strconv.Itoa(n)）
func FizzBuzz(n int) string {
	// TODO: 请补全实现
	return ""
}
`,
	},
	{
		ID: "04", Num: 4, Stage: "阶段 2：复合数据结构与内存",
		Title: "04. 数组与切片 (Len/Cap/扩容/隔离)", LessonDir: "lessons/04_arrays_and_slices",
		ExerciseDir: "exercises/04_slices",
		ExerciseStub: `package slicesx

// [练习 04] 切片过滤与安全切分
// 要求：
//   1. FilterEvens(nums []int) []int：过滤掉奇数，只保留偶数，保持原顺序（不修改原 nums）
//   2. SafeSubAppend(base []int, low, high, extra int) []int：
//      取 base[low:high] 并在末尾追加 extra，要求绝对不能修改原 base 中的元素！
func FilterEvens(nums []int) []int {
	// TODO: 请补全实现
	return nil
}

func SafeSubAppend(base []int, low, high, extra int) []int {
	// TODO: 提示：使用三下标全切片表达式 base[low:high:high] 或 slices.Clone
	sub := base[low:high]
	return append(sub, extra)
}
`,
	},
	{
		ID: "05", Num: 5, Stage: "阶段 2：复合数据结构与内存",
		Title: "05. Map 映射与 Set 集合模式", LessonDir: "lessons/05_maps_and_sets",
		ExerciseDir: "exercises/05_maps",
		ExerciseStub: `package mapsx

// [练习 05] 词频统计与 Set 去重
// 要求：
//   1. WordCount(sentence string) map[string]int：按空白拆词（strings.Fields）统计出现次数
//   2. UniqueStrings(items []string) []string：使用 map[string]struct{} 去重并保持原有顺序
func WordCount(sentence string) map[string]int {
	// TODO: 请补全实现（注意先 make 初始化 map）
	return nil
}

func UniqueStrings(items []string) []string {
	// TODO: 请补全实现
	return nil
}
`,
	},
	{
		ID: "06", Num: 6, Stage: "阶段 2：复合数据结构与内存",
		Title: "06. 指针、值传递与逃逸分析", LessonDir: "lessons/06_pointers_and_memory",
		ExerciseDir: "exercises/06_pointers",
		ExerciseStub: `package pointersx

// [练习 06] 原地指针操作与空指针防护
// 要求：
//   1. SwapPtr(a, b *int)：若 a 或 b 为 nil 则安全跳过，否则原地交换 *a 与 *b 的值
//   2. SafeAdd(p *int, delta int)：若 p 不为 nil，把 *p 增加 delta
func SwapPtr(a, b *int) {
	// TODO: 请补全实现
}

func SafeAdd(p *int, delta int) {
	// TODO: 请补全实现
}
`,
	},
	{
		ID: "07", Num: 7, Stage: "阶段 3：函数与错误处理",
		Title: "07. 函数、多返回值与闭包", LessonDir: "lessons/07_functions_and_closures",
		ExerciseDir: "exercises/07_functions",
		ExerciseStub: `package functionsx

// [练习 07] 闭包与高阶函数
// 要求：
//   1. MakeAccumulator(initVal int) func(int) int：
//      返回一个闭包，每次传入 delta 时累加到内部状态并返回最新总和
//   2. FilterInts(nums []int, pred func(int) bool) []int：
//      返回所有满足 pred(n) == true 的元素
func MakeAccumulator(initVal int) func(int) int {
	// TODO: 请补全实现
	return func(delta int) int {
		return initVal
	}
}

func FilterInts(nums []int, pred func(int) bool) []int {
	// TODO: 请补全实现
	return nil
}
`,
	},
	{
		ID: "08", Num: 8, Stage: "阶段 3：函数与错误处理",
		Title: "08. defer 延迟栈与 panic/recover", LessonDir: "lessons/08_defer_panic_recover",
		ExerciseDir: "exercises/08_defer",
		ExerciseStub: `package deferx

import "fmt"

// [练习 08] 利用 defer 修改命名返回值 & recover 捕获 panic
// 要求：
//   1. SafeExecute(fn func()) (err error)：
//      调用 fn()；如果 fn 发生 panic，使用 defer + recover 捕获并转为非空 error 返回；不 panic 返回 nil
//   2. DoubleByDefer(x int) (res int)：
//      先将 res = x，再注册一个 defer 使最终返回的 res 翻倍 (res * 2)
func SafeExecute(fn func()) (err error) {
	// TODO: 请在 defer 中调用 recover()，若 r != nil 则设置 err = fmt.Errorf("recovered: %v", r)
	_ = fmt.Sprintf
	fn()
	return nil
}

func DoubleByDefer(x int) (res int) {
	res = x
	// TODO: 使用 defer 修改命名返回值 res = res * 2
	return res
}
`,
	},
	{
		ID: "09", Num: 9, Stage: "阶段 3：函数与错误处理",
		Title: "09. 错误处理 (%w / Is / As / Join)", LessonDir: "lessons/09_error_handling",
		ExerciseDir: "exercises/09_errors",
		ExerciseStub: `package errorsx

import (
	"errors"
	"fmt"
)

// [练习 09] 自定义错误、%w 包装与 errors.As 提取
// 要求：
//   1. 为 HTTPError 实现 error 接口：Error() string 返回如 "HTTP 404: not found"
//   2. WrapHTTPError(code int, msg string) error：使用 %w 包装一个 *HTTPError 并附上操作上下文
//   3. ExtractStatusCode(err error) (int, bool)：使用 errors.As 提取状态码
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
`,
	},
	{
		ID: "10", Num: 10, Stage: "阶段 4：结构体、接口与泛型",
		Title: "10. 结构体、方法接收者与嵌入组合", LessonDir: "lessons/10_structs_and_methods",
		ExerciseDir: "exercises/10_structs",
		ExerciseStub: `package structsx

import "errors"

// [练习 10] 结构体方法与状态校验
// 要求：
//   实现 BankAccount 的 Withdraw(amount float64) error：
//   - 若 amount <= 0，返回错误
//   - 若 amount > a.Balance，返回错误（且不能扣减余额）
//   - 否则扣减 a.Balance 并返回 nil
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
`,
	},
	{
		ID: "11", Num: 11, Stage: "阶段 4：结构体、接口与泛型",
		Title: "11. 接口、胖指针与 typed-nil 陷阱", LessonDir: "lessons/11_interfaces_and_polymorphism",
		ExerciseDir: "exercises/11_interfaces",
		ExerciseStub: `package interfacesx

import "fmt"

// [练习 11] 实现 fmt.Stringer 接口 & 修复 typed-nil 陷阱
// 要求：
//   1. 为 Book 实现 String() string，返回格式如 "《Go编程》- Recall"
//   2. 修复 CheckPositive(n int) error：n <= 0 时返回 &CheckErr{...}，n > 0 时必须返回真正的 nil 接口！
type Book struct {
	Title  string
	Author string
}

func (b Book) String() string {
	// TODO: 返回格式化的书名与作者，例如 fmt.Sprintf("《%s》- %s", b.Title, b.Author)
	_ = fmt.Sprintf
	return ""
}

type CheckErr struct{ Msg string }

func (e *CheckErr) Error() string { return e.Msg }

func CheckPositive(n int) error {
	var err *CheckErr
	if n <= 0 {
		err = &CheckErr{Msg: "must be positive"}
		return err
	}
	// TODO: 修复下面的 typed-nil 陷阱（当前返回 err 会导致 err != nil 为 true！）
	return err
}
`,
	},
	{
		ID: "12", Num: 12, Stage: "阶段 4：结构体、接口与泛型",
		Title: "12. 泛型 (约束 / ~T / Stack[T])", LessonDir: "lessons/12_generics",
		ExerciseDir: "exercises/12_generics",
		ExerciseStub: `package genericsx

// [练习 12] 泛型去重函数 Unique
// 要求：
//   实现 Unique[T comparable](items []T) []T：
//   按原切片首次出现的顺序去重并返回新切片（提示：用 map[T]struct{} 记录已见过元素）。
func Unique[T comparable](items []T) []T {
	// TODO: 请补全实现
	return nil
}
`,
	},
	{
		ID: "13", Num: 13, Stage: "阶段 4：结构体、接口与泛型",
		Title: "13. 包管理、模块与首字母可见性", LessonDir: "lessons/13_packages_and_visibility",
		ExtraFiles:  []string{"helper/mathutil.go"},
		ExerciseDir: "exercises/13_packages",
		ExerciseStub: `package packagesx

import "goWorkSpace/lessons/13_packages_and_visibility/helper"

// [练习 13] 跨包调用与封装练习
// 要求：
//   实现 CreateAndTopUp(owner string, initBal, addAmount int) int：
//   1. 调用 helper.NewWallet(owner, initBal) 创建钱包
//   2. 调用 w.Add(addAmount) 充值
//   3. 返回 w.Balance() 余额
func CreateAndTopUp(owner string, initBal, addAmount int) int {
	// TODO: 请使用导入的 helper 包补全实现
	_ = helper.DefaultRate
	return 0
}
`,
	},
	{
		ID: "14", Num: 14, Stage: "阶段 5：并发、标准库与工程测试",
		Title: "14. Goroutine、Channel 与 select", LessonDir: "lessons/14_goroutines_and_channels",
		ExerciseDir: "exercises/14_channels",
		ExerciseStub: `package channelsx

// [练习 14] Worker Pool 并发平方计算
// 要求：
//   实现 ConcurrentSquares(nums []int) int：
//   启动协程计算每个数字的平方并发送到 channel，最后汇总所有平方和返回。
func ConcurrentSquares(nums []int) int {
	// TODO: 创建一个缓冲 channel ch := make(chan int, len(nums))，
	// 对每个 n 启动 goroutine 发送 n*n，最后接收 len(nums) 次并求和。
	return 0
}
`,
	},
	{
		ID: "15", Num: 15, Stage: "阶段 5：并发、标准库与工程测试",
		Title: "15. Mutex/Atomic/Once 与 Context", LessonDir: "lessons/15_sync_and_context",
		RecommendRac: true,
		ExerciseDir:  "exercises/15_sync_context",
		ExerciseStub: `package syncctx

import (
	"context"
	"sync"
)

// [练习 15] 并发安全计数器 + Context 取消响应
// 要求：
//   1. 为 SafeMap 实现并发安全的 Set / Get（使用 sync.RWMutex）
//   2. 实现 WaitOrCancel(ctx context.Context, ch <-chan string) (string, error)：
//      使用 select 同时监听 ch 和 ctx.Done()；若 ctx 先取消，返回 "", ctx.Err()
type SafeMap struct {
	mu   sync.RWMutex
	data map[string]int
}

func NewSafeMap() *SafeMap {
	return &SafeMap{data: make(map[string]int)}
}

func (m *SafeMap) Set(k string, v int) {
	// TODO: 加写锁 m.mu.Lock() 并 defer m.mu.Unlock()
}

func (m *SafeMap) Get(k string) (int, bool) {
	// TODO: 加读锁 m.mu.RLock() 并 defer m.mu.RUnlock()
	return 0, false
}

func WaitOrCancel(ctx context.Context, ch <-chan string) (string, error) {
	// TODO: 使用 select 监听 <-ch 与 <-ctx.Done()
	return "", nil
}
`,
	},
	{
		ID: "16", Num: 16, Stage: "阶段 5：并发、标准库与工程测试",
		Title: "16. JSON/Time 标准库与单元测试", LessonDir: "lessons/16_testing_and_stdlib",
		ExtraFiles:  []string{"calc_test.go"},
		HasTest:     true,
		ExerciseDir: "exercises/16_testing_json",
		ExerciseStub: `package stdlibx

import (
	"encoding/json"
	"time"
)

// [练习 16] JSON Tag 与时间解析
// 要求：
//   1. 给 UserProfile 补充正确 JSON Tag：Name -> "name", Bio -> "bio,omitempty", Token -> "-"
//   2. 实现 FormatDateOnly(dateTimeStr string) (string, error)：
//      将 "2026-11-26 21:30:00" 解析为 time.Time，并格式化返回纯日期 "2026-11-26"
type UserProfile struct {
	Name  string // TODO: 加上 ` + "`" + `json:"name"` + "`" + `
	Bio   string // TODO: 加上 ` + "`" + `json:"bio,omitempty"` + "`" + `
	Token string // TODO: 加上 ` + "`" + `json:"-"` + "`" + `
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
`,
	},
	{
		ID: "17", Num: 17, Stage: "阶段 6：现代特性与综合实战",
		Title: "17. Go 1.23~1.27 现代特性 (iter/os.Root/synctest)", LessonDir: "lessons/17_modern_go_features",
		ExtraFiles:  []string{"modern_test.go"},
		HasTest:     true,
		ExerciseDir: "exercises/17_modern_go",
		ExerciseStub: `package moderngo

import (
	"iter"
	"os"
)

// [练习 17] Go 1.23~1.27 现代新特性
// 要求：
//   1. FilterSeq[T any](items []T, pred func(T) bool) iter.Seq[T]：
//      返回一个 iter.Seq[T] 懒加载迭代器，只产出满足 pred(item) == true 的元素；
//      注意：当 yield(item) 返回 false 时必须立刻 return 停止迭代！
//   2. SafeReadUnderRoot(dir, relPath string) (string, error)：
//      使用 os.OpenRoot(dir) 安全读取 relPath 文件内容（记住 defer root.Close()），
//      从而自动拦截类似 "../secret.txt" 的路径穿越攻击。
func FilterSeq[T any](items []T, pred func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		// TODO: 遍历 items，若 pred(v) 为真则调用 yield(v)；若 !yield(v) 则 return
		_ = items
		_ = pred
		_ = yield
	}
}

func SafeReadUnderRoot(dir, relPath string) (string, error) {
	// TODO: 使用 os.OpenRoot(dir) 打开目录并读取 relPath，注意处理错误与 defer root.Close()
	_ = os.OpenRoot
	return "", nil
}
`,
	},
	{
		ID: "18", Num: 18, Stage: "阶段 6：现代特性与综合实战",
		Title: "18. 综合实战收官：并发任务调度网关 (TaskHub)", LessonDir: "lessons/18_capstone_task_hub",
		ExtraFiles:   []string{"hub_test.go"},
		HasTest:      true,
		RecommendRac: true,
		ExerciseDir:  "exercises/18_capstone",
		ExerciseStub: `package capstone

import (
	"context"
)

// [练习 18] 综合压轴：实现受控并发的有序批处理 Worker Pool
// 要求：
//   1. 使用不超过 workers 个并发 Goroutine 处理 jobs 中的每个任务（若 workers <= 0，按 1 处理）
//   2. 返回切片 results 的长度与元素顺序必须与输入 jobs 严格一一对应（按原始下标填入 results[idx]）
//   3. 只要任意任务返回非 nil error，或传入的 ctx 被取消/超时：
//      - 尽快通过子 context 取消尚未完成的其余任务
//      - 等待全部 worker 协程优雅退出后再返回第一个遇到的错误（无协程泄漏、无 -race 数据竞争！）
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
`,
	},
}

func findLessonByID(id string) (LessonMeta, bool) {
	for _, l := range lessonsCatalog {
		if l.ID == id {
			return l, true
		}
	}
	return LessonMeta{}, false
}
