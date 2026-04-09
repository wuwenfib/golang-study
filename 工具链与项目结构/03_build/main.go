// go build 演示：交叉编译 + ldflags 注入版本号
// 对应文章第三节
//
// 普通运行：
//   go run main.go
//
// 注入版本信息编译：
//   go build -ldflags "-X main.version=1.2.3 -X main.buildTime=2024-03-15" -o server main.go
//   ./server
//
// 交叉编译（在 Windows 上编译 Linux 二进制）：
//   GOOS=linux GOARCH=amd64 go build -o server-linux main.go

package main

import (
	"fmt"
	"runtime"
)

// 这两个变量由 -ldflags 在编译时注入
// 默认值在 go run 时生效
var (
	version   = "dev"
	buildTime = "unknown"
)

func main() {
	fmt.Printf("版本：%s\n", version)
	fmt.Printf("构建时间：%s\n", buildTime)
	fmt.Printf("运行平台：%s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Go 版本：%s\n", runtime.Version())

	fmt.Println()
	fmt.Println("交叉编译示例命令：")
	examples := []string{
		`GOOS=linux   GOARCH=amd64 go build -o server-linux   main.go`,
		`GOOS=windows GOARCH=amd64 go build -o server.exe     main.go`,
		`GOOS=darwin  GOARCH=arm64 go build -o server-mac-arm main.go`,
	}
	for _, e := range examples {
		fmt.Println(" ", e)
	}
}
