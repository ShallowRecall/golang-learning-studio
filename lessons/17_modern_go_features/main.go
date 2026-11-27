// ============================================================================
// 第 17 课：Go 1.23 ~ 1.27 现代新特性 (iter / unique / os.Root / WaitGroup.Go)
// ============================================================================
// 运行本课：go run ./lessons/17_modern_go_features
// 运行单测与基准：go test -v -bench=. ./lessons/17_modern_go_features
// ============================================================================

package main

import (
	"fmt"
	"iter"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"unique"
)

// [语法] Go 1.23+ iter.Seq[V]：标准函数式迭代器，签名即 func(yield func(V) bool)
// 只要返回 bool 的 yield 收到 false（例如调用方 break），生产者立刻停止生成！
func Fibonacci(limit int) iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1
		for a <= limit {
			if !yield(a) {
				return // 调用方 break / return 时提前终止，零内存浪费
			}
			a, b = b, a+b
		}
	}
}

func demoIterators() {
	fmt.Println("=== 1. iter.Seq 懒加载迭代器与 slices/maps 生态 ===")

	// [最佳实践] 可以像内置切片一样直接 for v := range Fibonacci(50)
	var early []int
	for n := range Fibonacci(100) {
		if n > 20 {
			break // 触发 yield 返回 false，生成器立刻退出
		}
		early = append(early, n)
	}
	fmt.Println("提前 break 的斐波那契:", early)
	// -> 输出: 提前 break 的斐波那契: [0 1 1 2 3 5 8 13]

	// slices.Collect 直接把任意 iter.Seq 收集为切片
	allSmall := slices.Collect(Fibonacci(15))
	fmt.Println("slices.Collect(<=15):", allSmall)
	// -> 输出: slices.Collect(<=15): [0 1 1 2 3 5 8 13]

	// maps.Keys + slices.Sorted 一行实现确定性有序遍历 Map
	scores := map[string]int{"Go": 99, "Kotlin": 92, "Python": 90}
	sortedLangs := slices.Sorted(maps.Keys(scores))
	fmt.Println("有序遍历 Map Key:", sortedLangs)
	// -> 输出: 有序遍历 Map Key: [Go Kotlin Python]
}

type RouteTag struct {
	Service string
	Env     string
}

func demoUnique() {
	fmt.Println("\n=== 2. unique.Make 值驻留 (Interning) 与 O(1) 判等 ===")

	// [原理] unique.Make[T] 将值归一化驻留到全局并发安全表，返回仅占 1 个指针大小的 Handle[T]
	// 两个不同地方创建的相同结构体，Handle 相等判断只需比较单个指针，且共享同一份底层数据！
	h1 := unique.Make(RouteTag{Service: "auth-gateway", Env: "prod"})
	h2 := unique.Make(RouteTag{Service: "auth-gateway", Env: "prod"})
	h3 := unique.Make(RouteTag{Service: "auth-gateway", Env: "staging"})

	fmt.Printf("h1 == h2: %v, h1 == h3: %v, h1.Value(): %+v\n", h1 == h2, h1 == h3, h1.Value())
	// -> 输出: h1 == h2: true, h1 == h3: false, h1.Value(): {Service:auth-gateway Env:prod}
}

func demoOSRoot() {
	fmt.Println("\n=== 3. os.OpenRoot (Go 1.24+) 根目录受限路径访问 ===")

	tmpDir, err := os.MkdirTemp("", "go-root-demo-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmpDir)

	// 在根目录外放一个敏感文件，在根目录内放一个合法文件
	outsideSecret := filepath.Join(tmpDir, "secret.txt")
	publicDir := filepath.Join(tmpDir, "public")
	_ = os.MkdirAll(publicDir, 0o755)
	_ = os.WriteFile(outsideSecret, []byte("TOP_SECRET"), 0o644)
	_ = os.WriteFile(filepath.Join(publicDir, "hello.txt"), []byte("hello os.Root"), 0o644)

	// [最佳实践] os.OpenRoot 在路径解析层阻止 ../ 和越权符号链接；它不是完整的进程/网络沙盒
	root, err := os.OpenRoot(publicDir)
	if err != nil {
		panic(err)
	}
	defer root.Close()

	okBytes, err := root.ReadFile("hello.txt")
	fmt.Printf("合法读取 hello.txt: %q (err=%v)\n", string(okBytes), err)
	// -> 输出: 合法读取 hello.txt: "hello os.Root" (err=<nil>)

	_, escapeErr := root.ReadFile("../secret.txt")
	fmt.Printf("拦截越权路径 ../secret.txt: err=%v\n", escapeErr)
	// -> 输出: 拦截越权路径 ../secret.txt: err=openat ../secret.txt: path escapes from parent
}

func demoWaitGroupGo() {
	fmt.Println("\n=== 4. sync.WaitGroup.Go (Go 1.25+) 极简协程管理 ===")

	var wg sync.WaitGroup
	var mu sync.Mutex
	var results []string

	// [对比] 旧写法需要手写 wg.Add(1) 与 defer wg.Done()；Go 1.25+ 直接用 wg.Go(func() { ... })
	for i := range 3 {
		wg.Go(func() {
			mu.Lock()
			results = append(results, fmt.Sprintf("task-%d", i))
			mu.Unlock()
		})
	}
	wg.Wait()
	slices.Sort(results)
	fmt.Println("WaitGroup.Go 完成:", results)
	// -> 输出: WaitGroup.Go 完成: [task-0 task-1 task-2]
}

func main() {
	demoIterators()
	demoUnique()
	demoOSRoot()
	demoWaitGroupGo()
}
