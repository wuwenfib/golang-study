// 包管理：import 规则演示
// 对应文章第二节
//
// 运行方式：go run 02_packages.go
//
// 注意：Go 不允许导入未使用的包，否则编译报错：
//   "os" imported and not used
// 本文件只演示合法写法。
package main

import (
	"fmt"
	"strconv" // 用于类型转换演示
)

func main() {
	// 演示 import 用了就必须用
	s := strconv.Itoa(42) // int → string
	fmt.Println("strconv.Itoa(42):", s)

	n, err := strconv.Atoi("123") // string → int
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}
	fmt.Println("strconv.Atoi(\"123\"):", n)

	// 错误的转换：返回零值 + error
	bad, err := strconv.Atoi("not-a-number")
	fmt.Println("bad value:", bad, "err:", err) // bad=0, err≠nil
}
