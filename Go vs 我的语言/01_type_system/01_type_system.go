// 类型系统：静态强类型，但不啰嗦
// 对应文章第一节
package main

import "fmt"

func main() {
	// ---- 短变量声明 := ----
	name := "Alice"  // string
	age := 30        // int
	pi := 3.14       // float64
	ok := true       // bool
	fmt.Println(name, age, pi, ok)

	// 类型确定后不可改变（取消注释会编译报错）
	// x := 42
	// x = "hello" // cannot use "hello" (type string) as type int

	// ---- 零值：每个变量都有默认值 ----
	var count int    // 0
	var greeting string // ""
	var flag bool    // false
	fmt.Println(count, greeting, flag)

	// ---- nil slice 与 nil map 的区别 ----
	var s []int
	fmt.Println("s == nil:", s == nil) // true
	fmt.Println("len(s):", len(s))     // 0
	s = append(s, 1, 2, 3)            // nil slice 可以直接 append
	fmt.Println("s after append:", s)  // [1 2 3]

	var m map[string]int
	fmt.Println("m[\"key\"]:", m["key"]) // 0，读取 nil map 返回零值，不 panic
	// m["key"] = 1  // 取消注释：panic！写入 nil map 会崩溃

	// 正确做法：make 初始化后再写入
	m = make(map[string]int)
	m["key"] = 1
	fmt.Println("m[\"key\"] after make:", m["key"]) // 1
}
