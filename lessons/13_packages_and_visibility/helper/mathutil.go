// ============================================================================
// 第 13 课（子包）：包可见性与导出规则示例包
// ============================================================================
// [语法] 同一个目录下的所有 .go 文件必须属于同一个 package（本目录统一为 package helper）。
// 包名惯例：简短、全小写、不使用下划线或驼峰，通常与所在目录名一致。
package helper

// [语法] 首字母大写（PascalCase）= 公开导出（Exported），其他包 import 后可以访问。
const DefaultRate = 1.1

// [语法] 首字母小写（camelCase）= 包内私有（Unexported），仅 helper 包内部可用，外部包不可见。
const internalSecretOffset = 100

// 导出的结构体：注意结构体可导出，但它的私有字段依然不能被外部直接读写！
type Wallet struct {
	Owner   string // 外部可读写
	balance int    // 外部不可直接访问，必须通过导出的公开方法封装安全修改
}

// NewWallet 是导出的构造函数
func NewWallet(owner string, initBalance int) *Wallet {
	return &Wallet{
		Owner:   owner,
		balance: initBalance,
	}
}

// Balance 是导出的只读 getter（[最佳实践] Go getter 习惯直接叫 Balance()，不加 Get 前缀）
func (w *Wallet) Balance() int {
	return w.balance
}

// Add 演示外部可调用的导出方法，内部可以调用私有辅助函数 sanitizeAmount
func (w *Wallet) Add(amount int) {
	w.balance += sanitizeAmount(amount)
}

// 包内私有函数：外部无法调用 helper.sanitizeAmount
func sanitizeAmount(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

// CalcWithOffset 演示导出函数访问包内私有常量
func CalcWithOffset(x int) int {
	return x + internalSecretOffset
}
