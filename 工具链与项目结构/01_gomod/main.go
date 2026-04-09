// go mod 模块系统演示
// 对应文章第一节
//
// 运行：go run main.go
//
// 本文件演示：
//   - go.mod 文件作用
//   - 依赖管理的生命周期
//   - 常用 go mod 命令

package main

import (
	"fmt"
	"runtime"
)

func main() {
	// 打印当前模块的运行时信息
	fmt.Println("=== go mod 信息 ===")
	fmt.Printf("Go 版本：%s\n", runtime.Version())
	fmt.Printf("操作系统：%s\n", runtime.GOOS)
	fmt.Printf("架构：%s\n", runtime.GOARCH)
	fmt.Printf("CPU 核数：%d\n", runtime.NumCPU())

	fmt.Println()
	fmt.Println("常用 go mod 命令：")
	commands := []string{
		"go mod init github.com/yourname/myapp  // 初始化模块",
		"go get github.com/gin-gonic/gin        // 添加依赖",
		"go mod tidy                            // 清理未使用依赖",
		"go mod verify                          // 校验依赖 hash",
		"go mod graph                           // 打印依赖关系图",
	}
	for _, cmd := range commands {
		fmt.Println(" ", cmd)
	}
}
