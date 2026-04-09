// 工具链演示：go fmt / go vet / go test 配合示例
// 对应文章第五节
//
// 本文件故意保留「格式混乱」的写法，运行以下命令体验工具链：
//
//   go fmt ./...          # 自动格式化，统一风格
//   go vet ./...          # 静态检查
//   go test ./...         # 运行同目录下 *_test.go 中的测试
//   go build ./...        # 编译所有包
package main

import "fmt"

// Add 两数之和（供测试文件使用）
func Add(a, b int) int {
	return a + b
}

// Max 返回两数中较大值
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println("Add(3, 4) =", Add(3, 4))
	fmt.Println("Max(10, 7) =", Max(10, 7))

	// go fmt 会统一格式，例如：
	// - 缩进永远用 Tab
	// - 花括号不换行
	// - 运算符两侧空格
	// 团队无需争论风格，工具说了算
	fmt.Println("运行 `go fmt ./...` 统一格式")
	fmt.Println("运行 `go vet ./...` 检查常见错误")
}
