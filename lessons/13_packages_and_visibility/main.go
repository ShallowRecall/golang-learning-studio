// ============================================================================
// 第 13 课：包管理（Package / Module）与可见性规则
// ============================================================================
// 学习目标：
//   1. 理解 Go Module（go.mod）与内部子包的导入路径规则
//   2. 掌握 Go 独有的可见性规则：首字母大写导出，小写包内私有（无 public/private 关键字）
//   3. 了解 Getter 命名惯例（Balance() 而非 GetBalance()）与封装实践
//   4. 了解 internal/ 目录约定与避免循环依赖（Circular Import）
//
// 目录结构：
//   lessons/13_packages_and_visibility/
//   ├── main.go               (package main)
//   └── helper/
//       └── mathutil.go       (package helper)
//
// 运行方式：
//   go run ./lessons/13_packages_and_visibility
// ============================================================================

package main

import (
	"fmt"

	// [语法] 导入路径格式 = "<go.mod 中的 module 名>/<相对模块根目录的文件夹路径>"
	// 本工作区 go.mod 第一行是 `module goWorkSpace`，因此导入路径如下：
	"goWorkSpace/lessons/13_packages_and_visibility/helper"
)

func main() {
	fmt.Println("=== 1. 访问导出常量与函数 ===")
	fmt.Println("helper.DefaultRate =", helper.DefaultRate)
	fmt.Println("helper.CalcWithOffset(5) =", helper.CalcWithOffset(5))

	// [避坑] 下面这行会编译报错，因为 internalSecretOffset 首字母小写，属于 helper 包私有：
	// fmt.Println(helper.internalSecretOffset)

	fmt.Println("\n=== 2. 跨包结构体的封装与私有字段保护 ===")
	w := helper.NewWallet("Recall", 500)
	w.Add(200)
	w.Add(-999) // 会被 helper 私有函数 sanitizeAmount 过滤

	// w.balance 不可直接读写，只能通过导出方法 w.Balance() 安全读取
	fmt.Printf("所有者: %s, 当前余额: %d\n", w.Owner, w.Balance())

	/*
		[原理] 工程组织补充知识：
		1. Go 严格禁止循环依赖（package A import B 且 B import A 会直接编译失败），
		   这倒逼开发者保持清晰的层次架构（提取公共接口/模型到第三包）。
		2. 名为 `internal/` 的目录有编译器级保护：仅允许其父级目录树下的包导入，
		   非常适合隐藏不希望外部项目依赖的内部实现。
	*/
}

/*
================================================================================
本课速记卡片（Cheat Sheet）：
  1. Go 没有 public / protected / private 关键字，全靠首字母大小写控制可见性。
  2. import 路径基于 go.mod 的 module 声明 + 子目录路径。
  3. 同一目录下的所有 .go 文件同属一个 package，可以直接互相调用私有函数。
  4. 下一课：lessons/14_goroutines_and_channels（Go 并发核心：协程与通道）
================================================================================
*/
