// 五语言对照台数据 + 16 课共 32 道交互式易错坑小测

window.COMPARE_TOPICS = [
  {
    id: "vars",
    title: "1. 变量、常量与枚举",
    takeaway: "Go 函数内用 := 声明，且未使用局部变量会直接编译报错；枚举靠 const + iota 生成。",
    snippets: {
      go: `const (\n    _ = iota\n    Read = 1 << (iota - 1) // 1\n    Write                  // 2\n)\nname := "Recall"\na, b := 1, 2\na, b = b, a`,
      java: `enum Perm {\n    READ(1), WRITE(2);\n    final int code;\n    Perm(int c) { this.code = c; }\n}\nvar name = "Recall";\nint tmp = a; a = b; b = tmp;`,
      kotlin: `enum class Perm(val code: Int) {\n    READ(1), WRITE(2)\n}\nval name = "Recall" // 不可变\nvar count = 0       // 可变`,
      python: `from enum import IntFlag\nclass Perm(IntFlag):\n    READ = 1\n    WRITE = 2\nname = "Recall"\na, b = b, a`,
      js: `const Perm = Object.freeze({\n  READ: 1,\n  WRITE: 2,\n});\nconst name = "Recall";\n[a, b] = [b, a];`
    }
  },
  {
    id: "strings",
    title: "2. 字符串与中文编码",
    takeaway: "Go 的 len(s) 返回 UTF-8 字节数（中文占 3 字节）；按字符处理要转 []rune 或用 utf8.RuneCountInString。",
    snippets: {
      go: `s := "Go语言"\nlen(s)                    // 8 (bytes)\nlen([]rune(s))            // 4 (runes)\nr := []rune(s)\nr[2] = '编'\ns2 := string(r)`,
      java: `String s = "Go语言";\ns.length();                // 4 (UTF-16 码元)\ns.codePointCount(0, s.length());\nvar sb = new StringBuilder(s);\nsb.setCharAt(2, '编');`,
      kotlin: `val s = "Go语言"\ns.length // 4\nval s2 = buildString {\n    append("Go")\n    append("编程")\n}`,
      python: `s = "Go语言"\nlen(s)            # 4 (Unicode 字符数)\nlen(s.encode())   # 8 (UTF-8 字节数)\ns2 = s[:2] + "编程"`,
      js: `const s = "Go语言";\ns.length; // 4 (注意 Emoji 占 2 UTF-16 码元)\n[..."Go🚀"].length; // 3\nnew TextEncoder().encode(s).length; // 8`
    }
  },
  {
    id: "slices",
    title: "3. 动态数组 / 切片",
    takeaway: "Python/JS 切片会新建副本；Go 切片 s[1:3] 共享底层数组内存！想隔离必须用 s[1:3:3] 或 slices.Clone。",
    snippets: {
      go: `base := []int{1, 2, 3, 4, 5}\n// 安全三下标切分(Cap=2)，append 不污染 base\nsub := base[1:3:3]\nsub = append(sub, 99)\nslices.Sort(base)`,
      java: `var base = new ArrayList<>(List.of(1,2,3,4,5));\n// subList 共享视图，独立拷贝需 new ArrayList\nvar sub = new ArrayList<>(base.subList(1, 3));\nsub.add(99);`,
      kotlin: `val base = mutableListOf(1, 2, 3, 4, 5)\nval sub = base.subList(1, 3).toMutableList()\nsub.add(99)\nbase.sort()`,
      python: `base = [1, 2, 3, 4, 5]\n# Python 切片直接返回新列表副本\nsub = base[1:3]\nsub.append(99)\nbase.sort()`,
      js: `const base = [1, 2, 3, 4, 5];\n// slice 返回新数组，不共用内存\nconst sub = base.slice(1, 3);\nsub.push(99);`
    }
  },
  {
    id: "maps",
    title: "4. Map 判存与 Set 集合",
    takeaway: "Go 用 v, ok := m[k] 区分键不存在与零值；Set 惯用零字节开销的 map[T]struct{}。",
    snippets: {
      go: `m := make(map[string]int)\nif v, ok := m["k"]; ok {\n    fmt.Println(v)\n}\nset := map[string]struct{}{}\nset["go"] = struct{}{}`,
      java: `var m = new HashMap<String, Integer>();\nif (m.containsKey("k")) {\n    System.out.println(m.get("k"));\n}\nvar set = new HashSet<String>();\nset.add("go");`,
      kotlin: `val m = mutableMapOf<String, Int>()\nm["k"]?.let { println(it) }\nval set = mutableSetOf<String>()\nset.add("go")`,
      python: `m = {}\nif (v := m.get("k")) is not None:\n    print(v)\ns = set()\ns.add("go")`,
      js: `const m = new Map();\nif (m.has("k")) {\n  console.log(m.get("k"));\n}\nconst set = new Set();\nset.add("go");`
    }
  },
  {
    id: "errors",
    title: "5. 错误处理与错误链",
    takeaway: "Go 不用 try-catch 控制业务流程，而是显式返回 (T, error)，用 %w 包装 + errors.Is / errors.As 识别。",
    snippets: {
      go: `user, err := repo.Find(id)\nif err != nil {\n    if errors.Is(err, ErrNotFound) {\n        return nil, fmt.Errorf("svc: %w", err)\n    }\n    return nil, err\n}`,
      java: `try {\n    return repo.find(id);\n} catch (NotFoundException e) {\n    throw new ServiceException("svc", e);\n}`,
      kotlin: `runCatching { repo.find(id) }\n    .onFailure { if (it is NotFoundException) ... }\n    .getOrElse { ... }`,
      python: `try:\n    return repo.find(id)\nexcept NotFoundError as e:\n    raise ServiceError("svc") from e`,
      js: `try {\n  return await repo.find(id);\n} catch (e) {\n  if (e instanceof NotFoundError) {\n    throw new Error("svc", { cause: e });\n  }\n  throw e;\n}`
    }
  },
  {
    id: "oop",
    title: "6. 结构体组合 vs 类继承",
    takeaway: "Go 没有 class 与继承，用 struct + 匿名嵌入（组合）+ 接收者方法实现复用。",
    snippets: {
      go: `type Base struct{ ID int64 }\ntype Article struct {\n    Base // 匿名嵌入，ID 自动提升\n    Title string\n}\nfunc (a *Article) Rename(t string) {\n    a.Title = t\n}`,
      java: `class Base { long id; }\nclass Article extends Base {\n    String title;\n    void rename(String t) { this.title = t; }\n}`,
      kotlin: `open class Base(val id: Long)\nclass Article(id: Long, var title: String) : Base(id) {\n    fun rename(t: String) { title = t }\n}`,
      python: `class Base:\n    def __init__(self, id): self.id = id\nclass Article(Base):\n    def rename(self, t): self.title = t`,
      js: `class Base { constructor(id) { this.id = id; } }\nclass Article extends Base {\n  rename(t) { this.title = t; }\n}`
    }
  },
  {
    id: "iface",
    title: "7. 接口与多态",
    takeaway: "Go 接口完全非侵入（无需写 implements），推荐在调用方按需定义 1~3 个方法的小接口。",
    snippets: {
      go: `type Notifier interface { Notify(string) error }\ntype Email struct{}\n// 无需声明 implements，自动满足接口\nfunc (Email) Notify(m string) error { return nil }\nvar _ Notifier = Email{} // 编译期校验`,
      java: `interface Notifier { void notify(String m); }\nclass Email implements Notifier {\n    public void notify(String m) {}\n}`,
      kotlin: `interface Notifier { fun notify(m: String) }\nclass Email : Notifier {\n    override fun notify(m: String) {}\n}`,
      python: `from typing import Protocol\nclass Notifier(Protocol):\n    def notify(self, m: str) -> None: ...\nclass Email:\n    def notify(self, m: str) -> None: pass`,
      js: `// JS 动态鸭子类型；TS 中可用 interface\nclass Email {\n  notify(m) { /* 只要有 notify 方法即可 */ }\n}`
    }
  },
  {
    id: "generics",
    title: "8. 泛型约束",
    takeaway: "Go 泛型基于 GC Shape 编译，[]int 无需装箱；约束支持 ~T 匹配衍生自定义类型。",
    snippets: {
      go: `type Number interface { ~int | ~float64 }\nfunc Sum[T Number](s []T) T {\n    var total T\n    for _, v := range s { total += v }\n    return total\n}`,
      java: `static <T extends Number> double sum(List<T> list) {\n    double total = 0;\n    for (T v : list) total += v.doubleValue();\n    return total;\n}`,
      kotlin: `inline fun <reified T : Number> sum(list: List<T>): Double =\n    list.sumOf { it.toDouble() }`,
      python: `def sum_nums[T: (int, float)](items: list[T]) -> T:\n    return sum(items) # Python 3.12+ 泛型语法`,
      js: `// JS 无泛型；TypeScript 写法:\nfunction first<T>(arr: T[]): T | undefined {\n  return arr[0];\n}`
    }
  },
  {
    id: "concurrency",
    title: "9. 并发协程与超时控制",
    takeaway: "Go 无函数染色（不用 async/await 传染），用 go fn() + chan + context.WithTimeout 优雅管理并发与取消。",
    snippets: {
      go: `ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)\ndefer cancel()\nch := make(chan string, 1)\ngo func() { ch <- doWork() }()\nselect {\ncase res := <-ch: use(res)\ncase <-ctx.Done(): return ctx.Err()\n}`,
      java: `try (var scope = new StructuredTaskScope.ShutdownOnFailure()) {\n    var task = scope.fork(() -> doWork());\n    scope.joinUntil(Instant.now().plusMillis(100));\n    return task.get();\n}`,
      kotlin: `withTimeout(100L) {\n    val deferred = async { doWork() }\n    deferred.await()\n}`,
      python: `async with asyncio.timeout(0.1):\n    res = await asyncio.create_task(do_work())`,
      js: `const ctrl = new AbortController();\nsetTimeout(() => ctrl.abort(), 100);\nconst res = await fetch(url, { signal: ctrl.signal });`
    }
  },
  {
    id: "testing",
    title: "10. 表格驱动测试",
    takeaway: "Go 原生内置 go test 与 Benchmark，无需第三方测试框架，社区统一用切片表格 + t.Run 子测试。",
    snippets: {
      go: `func TestAdd(t *testing.T) {\n    cases := []struct{ name string; a, b, want int }{\n        {"ok", 2, 3, 5},\n    }\n    for _, tc := range cases {\n        t.Run(tc.name, func(t *testing.T) {\n            if Add(tc.a, tc.b) != tc.want { t.Fail() }\n        })\n    }\n}`,
      java: `@ParameterizedTest\n@CsvSource({"2, 3, 5"})\nvoid testAdd(int a, int b, int want) {\n    assertEquals(want, add(a, b));\n}`,
      kotlin: `@Test\nfun testAdd() {\n    listOf(Triple(2, 3, 5)).forEach { (a, b, want) ->\n        assertEquals(want, add(a, b))\n    }\n}`,
      python: `@pytest.mark.parametrize("a,b,want", [(2, 3, 5)])\ndef test_add(a, b, want):\n    assert add(a, b) == want`,
      js: `test.each([[2, 3, 5]])("add(%i,%i)", (a, b, want) => {\n  expect(add(a, b)).toBe(want);\n});`
    }
  }
];

// 每课 2 道精选易错题（共 32 题）
window.LESSON_QUIZZES = {
  "01": [
    {
      q: "下面这段代码会输出什么？",
      code: `val := "outer"\nif true {\n    val := "inner"\n    _ = val\n}\nfmt.Println(val)`,
      options: ["inner", "outer", "编译报错：重复声明 val", "空字符串"],
      answer: 1,
      explain: "if 代码块内使用 := 声明了一个全新的同名局部变量（变量遮蔽 Shadowing），外层 val 保持 \"outer\" 不变。"
    },
    {
      q: "关于 const 块中的 iota，下面描述正确的是？",
      code: `const (\n    _ = iota\n    A = 1 << iota\n    B\n)`,
      options: ["A=1, B=2", "A=2, B=4", "A=0, B=1", "编译报错"],
      answer: 1,
      explain: "第 0 行 _ = iota 消耗了 0；第 1 行 iota=1，所以 A = 1 << 1 = 2；第 2 行沿用表达式且 iota=2，B = 1 << 2 = 4。"
    }
  ],
  "02": [
    {
      q: `表达式 len("Go语言") 的返回值是多少？`,
      code: "",
      options: ["4", "6", "8", "12"],
      answer: 2,
      explain: "Go 的 len(string) 返回的是 UTF-8 字节数：'G'(1) + 'o'(1) + '语'(3) + '言'(3) = 8 字节；字符数是 4。"
    },
    {
      q: "在 Go 中将整数 65 转换为字符串 \"65\" 的正确方式是？",
      code: "",
      options: ["string(65)", "string(rune(65))", "strconv.Itoa(65)", "(string)65"],
      answer: 2,
      explain: "string(65) 会按 Unicode 码点转为 \"A\"；将数字转十进制文本必须使用 strconv.Itoa(65)。"
    }
  ],
  "03": [
    {
      q: "以下哪个说法符合 Go 中 switch 的行为？",
      code: `switch n := 1; n {\ncase 1:\n    fmt.Print("A")\ncase 2:\n    fmt.Print("B")\n}`,
      options: ["输出 AB（会穿透）", "只输出 A（默认自动 break）", "必须加括号 switch (n)", "编译报错：缺少 break"],
      answer: 1,
      explain: "Go 的 switch 每个 case 默认自带 break，不会穿透；只有显式写 fallthrough 才会执行紧邻的下一条 case。"
    },
    {
      q: "在 Go 1.22+ 中，for i := range 5 会输出哪些数字？",
      code: "",
      options: ["1 2 3 4 5", "0 1 2 3 4", "0 1 2 3 4 5", "语法错误"],
      answer: 1,
      explain: "for i := range N 从 0 迭代到 N-1（共 N 次），与 Python 的 range(5) 一致。"
    }
  ],
  "04": [
    {
      q: "下面代码输出 base 的内容是什么？",
      code: `base := []int{1, 2, 3, 4}\nsub := base[1:3]\nsub = append(sub, 99)\nfmt.Println(base)`,
      options: ["[1 2 3 4]", "[1 2 3 99]", "[1 2 99 4]", "运行时 panic"],
      answer: 1,
      explain: "sub := base[1:3] 的 len=2, cap=3（共享 base[1..3]），append 未扩容直接覆写了 base[3]！用 base[1:3:3] 可避免。"
    },
    {
      q: "关于 var s []int（nil 切片）和 s := []int{}（空切片），错误的是？",
      code: "",
      options: ["两者长度 len 都为 0", "两者都可以直接 append 元素", "两者在 json.Marshal 后结果相同", "var s []int 满足 s == nil"],
      answer: 2,
      explain: "nil 切片 JSON 序列化为 null，而空切片 []int{} 序列化为 []。"
    }
  ],
  "05": [
    {
      q: "下面两行代码依次执行的结果是？",
      code: `var m map[string]int\n_ = m["a"]\nm["a"] = 1`,
      options: ["第一行就 panic", "第一行返回 0，第二行写入 panic", "两行都正常", "编译报错"],
      answer: 1,
      explain: "nil map 读取会安全返回零值 0，但向 nil map 写入会触发 panic: assignment to entry in nil map。"
    },
    {
      q: "为什么 Go 社区常用 map[T]struct{} 表示 Set 集合？",
      code: "",
      options: ["查询速度比 map[T]bool 快 10 倍", "struct{} 占用 0 字节内存", "只有 struct{} 能并发安全写入", "语法强制要求"],
      answer: 1,
      explain: "空结构体 struct{} 占 0 字节，节省了 Value 的存储开销。"
    }
  ],
  "06": [
    {
      q: "在 Go 函数中返回局部变量的指针 return &localVar 是否安全？",
      code: "",
      options: ["不安全，会导致 C 语言那样的悬空指针", "完全安全，编译器逃逸分析会自动将其分配到堆上", "只有在 main 包中才安全", "会直接编译报错"],
      answer: 1,
      explain: "Go 编译器的逃逸分析发现局部变量的指针被返回到外部后，会自动将其分配到堆（Heap）并由 GC 管理。"
    },
    {
      q: "以下哪种类型通常不需要再传指针（如 *[]int）？",
      code: "",
      options: ["需要修改字段的大型 struct", "切片 []int 与 map[string]int", "需要区分缺失值的 *int", "带 sync.Mutex 的结构体"],
      answer: 1,
      explain: "slice、map、channel 描述符内部已经持有指向底层数据的指针，直接按值传递即可（除非要在函数内改切片本身长度并让外层可见）。"
    }
  ],
  "07": [
    {
      q: "在 Go 1.22+ 中运行下面代码，funcs 依次调用输出什么？",
      code: `var funcs []func() int\nfor i := range 3 {\n    funcs = append(funcs, func() int { return i })\n}`,
      options: ["3 3 3", "2 2 2", "0 1 2", "编译报错"],
      answer: 2,
      explain: "Go 1.22 修复了循环变量语义，每次迭代都会创建独立的变量 i，因此闭包分别捕获 0、1、2。"
    },
    {
      q: "把已有切片 s := []int{1, 2, 3} 传给可变参数函数 sum(nums ...int) 的正确写法是？",
      code: "",
      options: ["sum(s)", "sum(s...)", "sum(...s)", "sum(*s)"],
      answer: 1,
      explain: "Go 展开切片传入可变参数需要在变量名右侧加上 ...，即 sum(s...)。"
    }
  ],
  "08": [
    {
      q: "下面函数调用返回的值是多少？",
      code: `func f() (res int) {\n    res = 10\n    defer func() { res++ }()\n    return res\n}`,
      options: ["10", "11", "0", "编译报错"],
      answer: 1,
      explain: "命名返回值 res 在 return 赋值之后、真正退出之前被 defer 闭包修改为 11，因此最终返回 11。"
    },
    {
      q: "下面代码输出什么？",
      code: `x := 1\ndefer fmt.Print(x)\nx = 99`,
      options: ["99", "1", "0", "随机值"],
      answer: 1,
      explain: "defer 后直接传参会在“注册 defer 那一刻”立即求值拷贝（x=1），而不是函数退出时再取值。"
    }
  ],
  "09": [
    {
      q: "被 fmt.Errorf(\"wrap: %w\", ErrNotFound) 包装后的错误，如何正确判断底层是 ErrNotFound？",
      code: "",
      options: ["err == ErrNotFound", "errors.Is(err, ErrNotFound)", "err.Error() == \"ErrNotFound\"", "errors.As(err, ErrNotFound)"],
      answer: 1,
      explain: "%w 包装后外层已经是新错误对象，== 会返回 false；必须使用 errors.Is 穿透整条错误链比对。"
    },
    {
      q: "如果包装错误时误用了 %v 而不是 %w，会发生什么？",
      code: "",
      options: ["编译报错", "运行时 panic", "错误链断裂，errors.Is 和 errors.As 无法匹配底层错误", "程序性能下降"],
      answer: 2,
      explain: "%v 只会把底层错误转换成纯文本拼接进去，不会保留 Unwrap() 链条。"
    }
  ],
  "10": [
    {
      q: "当一个结构体需要修改自身字段，或者结构体体积较大时，方法应该使用？",
      code: "",
      options: ["值接收者 (t T)", "指针接收者 (t *T)", "静态方法", "都可以，值接收者也能改外部字段"],
      answer: 1,
      explain: "值接收者会拷贝整个结构体，无法修改调用方原对象；需要修改状态或避免拷贝应使用指针接收者 (t *T)。"
    },
    {
      q: "结构体 Article 匿名嵌入了 BaseModel 后，以下说法正确的是？",
      code: "",
      options: ["Article 继承了 BaseModel，可以直接当 BaseModel 传参", "这是组合与方法提升，art.ID 可直接访问但两者仍是不同类型", "Go 会自动生成虚函数表", "BaseModel 的小写字段也能跨包提升"],
      answer: 1,
      explain: "Go 的嵌入是组合委托而不是类继承，外层可直接访问被嵌入类型的导出字段/方法，但不能当父类替换传参。"
    }
  ],
  "11": [
    {
      q: "为什么 var e *MyError = nil; return e（返回类型为 error）后，调用方 if err != nil 会成立？",
      code: "",
      options: ["Go 编译器 Bug", "error 接口内部包含 (type=*MyError, data=nil)，type 非空所以接口不为 nil", "MyError 必须实现 Unwrap", "指针默认不为 nil"],
      answer: 1,
      explain: "接口是双指针结构 (动态类型, 动态值)，只有两者同时为 nil 时接口 == nil 才为 true。无错误请直接 return nil。"
    },
    {
      q: "如果只有指针接收者 func (s *SMS) Notify(m string) error，哪个类型满足 Notifier 接口？",
      code: "",
      options: ["仅 SMS 值类型", "仅 *SMS 指针类型", "SMS 和 *SMS 都满足", "都不满足"],
      answer: 1,
      explain: "值类型 T 的方法集不包含指针接收者方法，因此只有 *SMS 实现了 Notifier。"
    }
  ],
  "12": [
    {
      q: "泛型约束 type Number interface { ~int | ~float64 } 中的波浪号 ~ 起到什么作用？",
      code: "",
      options: ["表示取反排除 int", "匹配 int 本身以及所有以 int 为底层类型的衍生类型（如 type MyInt int）", "允许隐式转换成 float64", "表示指针类型"],
      answer: 1,
      explain: "~T 表示底层类型近似约束，没有 ~ 时 type MyInt int 无法传入该函数。"
    },
    {
      q: "内置约束 comparable 代表什么能力？",
      code: "",
      options: ["支持 < 和 > 大小比较", "支持 == 和 !=（因此可作为 map 的 Key）", "支持 + 加法", "等同于 any"],
      answer: 1,
      explain: "comparable 支持 == 和 !=；需要 < / > 大小比较请使用标准库 cmp.Ordered。"
    }
  ],
  "13": [
    {
      q: "Go 如何区分一个函数或结构体字段能否被其他包导入访问？",
      code: "",
      options: ["public / private 关键字", "export 关键字", "标识符首字母大小写（大写导出，小写包内私有）", "文件命名规则"],
      answer: 2,
      explain: "Go 靠首字母大小写决定可见性：PascalCase 跨包导出，camelCase 仅本包内部可见。"
    },
    {
      q: "关于 internal/ 目录，以下描述正确的是？",
      code: "",
      options: ["只是一个习惯命名，编译器不管", "编译器强制限制只有 internal 父目录树下的包才能导入它", "里面的函数只能被 main 调用", "不允许写测试文件"],
      answer: 1,
      explain: "internal/ 是 Go 工具链内置的访问隔离机制，可防止外部模块依赖你的内部实现。"
    }
  ],
  "14": [
    {
      q: "关于关闭 Channel（close(ch)），Go 社区的黄金法则是？",
      code: "",
      options: ["由接收方关闭最安全", "永远由发送方负责关闭，且不要重复关闭", "谁先处理完谁关闭", "Goroutine 退出时自动 close"],
      answer: 1,
      explain: "向已关闭的 channel 发送数据会触发 panic，只有发送方知道何时不再发送，因此应由发送方 close(ch)。"
    },
    {
      q: "从“已经关闭且缓冲区为空”的 channel 读取 v, ok := <-ch 会发生什么？",
      code: "",
      options: ["永久阻塞", "触发 panic", "立即返回 (零值, false)", "返回上一个旧值"],
      answer: 2,
      explain: "读取已关闭且空通道不会阻塞也不会 panic，而是立刻返回零值和 ok=false（for range 也是据此退出）。"
    }
  ],
  "15": [
    {
      q: "如果结构体中含有一个 sync.Mutex 字段，以下哪项是严重错误？",
      code: "",
      options: ["Lock() 后紧跟 defer Unlock()", "按值传递或拷贝这个结构体（如 func f(s MyStruct)）", "把 mu 放在被保护字段的上方", "使用 -race 运行测试"],
      answer: 1,
      explain: "拷贝包含 sync.Mutex 的结构体会导致锁状态被复制而失去互斥保护（go vet 会直接警告 copylocks）。"
    },
    {
      q: "创建 ctx, cancel := context.WithTimeout(...) 后为什么即使超时已发生也要写 defer cancel()？",
      code: "",
      options: ["语法强制要求，否则编译报错", "提前释放底层关联的 timer 和 goroutine 资源，防止泄漏", "不调用会触发 panic", "会自动回滚数据库事务"],
      answer: 1,
      explain: "如果业务在超时到达前提前完成，不调用 cancel() 会让底层定时器一直挂到超时为止，造成资源泄漏。"
    }
  ],
  "16": [
    {
      q: "在 Go 中格式化时间为 \"2026-11-26 21:30:00\" 应传入哪个布局字符串？",
      code: "",
      options: ["\"YYYY-MM-DD HH:mm:ss\"", "\"%Y-%m-%d %H:%M:%S\"", "\"2006-01-02 15:04:05\" (或 time.DateTime)", "\"2026-01-02 15:04:05\""],
      answer: 2,
      explain: "Go 固定使用参考时间 2006-01-02 15:04:05（记忆口诀 1月2日3点4分5秒2006年），Go 1.20+ 也可用 time.DateTime 常量。"
    },
    {
      q: "Struct Tag `json:\"remark,omitempty\"` 的作用是？",
      code: "",
      options: ["忽略该字段永远不输出", "当 Remark 为零值（如空字符串）时不在 JSON 中输出该字段", "把 null 转成空字符串", "只允许反序列化不允许序列化"],
      answer: 1,
      explain: "omitempty 在字段为零值时省略输出；彻底忽略字段应使用 `json:\"-\"`。"
    }
  ]
};
