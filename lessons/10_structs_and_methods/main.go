// ============================================================================
// 第 10 课：结构体（Struct）、方法（Method）与组合（Embedding）
// ============================================================================
// 学习目标：
//   1. 掌握结构体定义、匿名结构体与结构体标签（Struct Tags）
//   2. 彻底分清“值接收者 (T)”与“指针接收者 (*T)”的区别与选择原则
//   3. 掌握 Go 的“组合优于继承”——结构体嵌入（Embedding）与字段/方法提升
//   4. 了解构造函数 NewXxx 惯例与 Functional Options 可选参数模式
//
// 运行方式：
//   go run ./lessons/10_structs_and_methods
// ============================================================================

package main

import "fmt"

// ============================================================================
// 1. 结构体定义与 Struct Tag
// ============================================================================

// [语法] 首字母大写的字段可跨包导出（Exported），小写仅本包可见。
// [语法] 反引号里的 `json:"..."` 是结构体标签（Tag），运行时可通过反射或 encoding/json 读取。
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	password string // 小写私有字段，外部包和 encoding/json 都看不到
}

// [最佳实践] Go 没有构造函数关键字，惯例是提供 NewXxx(...) 工厂函数完成校验和默认值初始化。
func NewUser(id int64, username string) *User {
	return &User{
		ID:       id,
		Username: username,
		password: "******",
	}
}

// ============================================================================
// 2. 方法（Method）：值接收者 vs 指针接收者
// ============================================================================

type Account struct {
	Owner   string
	Balance float64
}

// [语法] 值接收者 (a Account)：方法内部收到的是 Account 的副本，无法修改原对象状态
func (a Account) Summary() string {
	return fmt.Sprintf("%s 的账户余额: %.2f", a.Owner, a.Balance)
}

// [语法] 指针接收者 (a *Account)：方法内部直接操作原对象，可以修改字段，且避免大结构体拷贝
func (a *Account) Deposit(amount float64) {
	if amount <= 0 {
		return
	}
	a.Balance += amount
}

// ============================================================================
// 3. 组合优于继承：结构体嵌入（Struct Embedding）
// ============================================================================

type BaseModel struct {
	ID        int64
	CreatedBy string
}

func (b BaseModel) AuditInfo() string {
	return fmt.Sprintf("ID=%d, CreatedBy=%s", b.ID, b.CreatedBy)
}

// Article 嵌入了 BaseModel（只写类型名，不写字段名）
type Article struct {
	BaseModel // 匿名嵌入：BaseModel 的字段和方法会被“提升”到 Article 上
	Title     string
}

func main() {
	fmt.Println("=== 1. 结构体初始化与匿名结构体 ===")
	demoStructs()

	fmt.Println("\n=== 2. 值接收者 vs 指针接收者 ===")
	demoMethods()

	fmt.Println("\n=== 3. 结构体嵌入（组合） ===")
	demoEmbedding()
}

func demoStructs() {
	// 强烈建议使用“字段名: 值”的具名初始化，避免以后增删字段导致位置错乱
	u := NewUser(101, "Recall")
	fmt.Printf("NewUser: %+v\n", u)

	// [语法] 匿名结构体：常用于一次性测试数据或临时 JSON 解析结构
	cfg := struct {
		Host string
		Port int
	}{
		Host: "localhost",
		Port: 8080,
	}
	fmt.Printf("匿名结构体: %+v\n", cfg)
}

func demoMethods() {
	acc := Account{Owner: "Alice", Balance: 100}

	// [原理] Go 编译器会自动在值与指针间帮方法调用做取址/解引用转换：
	// 即使 acc 是值，调用指针接收者方法 acc.Deposit(50) 也会被自动转为 (&acc).Deposit(50)。
	acc.Deposit(50)
	fmt.Println(acc.Summary()) // -> 输出: Alice 的账户余额: 150.00

	// [最佳实践] 接收者一致性原则：
	// 如果一个结构体有任意一个方法需要用指针接收者（如修改状态），
	// 那么它的所有方法都推荐统一用指针接收者，保持接口实现行为一致。
}

func demoEmbedding() {
	art := Article{
		BaseModel: BaseModel{ID: 1, CreatedBy: "Recall"},
		Title:     "Go 组合模式详解",
	}

	// [语法] 被嵌入结构体的字段与方法可以直接通过外层对象访问（提升/Promotion）
	fmt.Println("直接访问嵌入字段 art.ID:", art.ID)
	fmt.Println("直接调用嵌入方法:", art.AuditInfo())
	fmt.Println("也可以显式访问:", art.BaseModel.CreatedBy)
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. Go 没有 class 和继承，通过“struct + 方法 + 组合嵌入”实现面向对象。
  2. 需要修改状态、或结构体较大时用指针接收者 (t *T)；只读小类型用值接收者 (t T)。
  3. 同一个结构体的方法，尽量统一接收者类型（全指针或全值），避免接口实现困惑。
  4. 嵌入不是继承：Article 并不是 BaseModel 的子类，只是把方法和字段委托提升了过来。
  5. 下一课：lessons/11_interfaces_and_polymorphism（鸭子类型接口、胖指针与 nil 陷阱）
================================================================================
*/
