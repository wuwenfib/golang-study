// go fmt 与 go vet 演示
// 对应文章第五节
//
// 运行 vet 检查：
//   go vet ./...
//
// 格式化：
//   go fmt ./...
//
// 注意：本文件故意保留了一处 go vet 会检测的问题（已注释），
// 取消注释后运行 go vet 可以看到报错信息。

package main

import "fmt"

func main() {
	// go fmt 会统一以下格式：
	// - 缩进用 Tab（不是空格）
	// - 运算符两侧加空格
	// - 花括号不换行
	x := 1 + 2
	fmt.Println("1 + 2 =", x)

	// go vet 示例：格式化字符串类型不匹配
	// 取消下面这行注释，运行 go vet ./... 会报错：
	// fmt.Printf("%d", "not-an-int") // vet: format %d has arg "not-an-int" of wrong type string

	// 正确写法
	name := "Go"
	count := 42
	fmt.Printf("语言：%s，版本计数：%d\n", name, count)

	// go vet 还能检测：
	// - Printf 参数数量不匹配
	// - 对 sync.Mutex 进行值拷贝（会导致锁失效）
	// - 对 sync/atomic 的错误使用
	// - unreachable code（return 后的代码）
	fmt.Println("运行 `go vet ./...` 检查上述问题")
}
