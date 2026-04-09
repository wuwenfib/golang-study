// 新手必踩的三个坑
// 对应文章第四节
package main

import (
	"fmt"
	"strconv"
	"sync"
)

// ---- 坑 1：for range 变量捕获（演示修复写法）----

func trapClosureFixed() {
	fmt.Println("=== 坑1：闭包变量捕获（修复版）===")
	var wg sync.WaitGroup
	results := make([]int, 3)

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(n int) { // 显式传参，捕获的是副本
			defer wg.Done()
			results[n] = n
		}(i)
	}
	wg.Wait()
	fmt.Println("results:", results) // [0 1 2]
}

// ---- 坑 2：map 并发读写——使用 sync.Map 演示 ----

func trapMapConcurrency() {
	fmt.Println("\n=== 坑2：map 并发安全（sync.Map）===")
	var sm sync.Map
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", n)
			sm.Store(key, n*n)
		}(i)
	}
	wg.Wait()

	sm.Range(func(k, v any) bool {
		fmt.Printf("  %v = %v\n", k, v)
		return true
	})
}

// ---- 坑 3：不要忽略 error ----

func trapIgnoreError() {
	fmt.Println("\n=== 坑3：error 不应被忽略 ===")

	// 危险写法：丢弃 error，result 是零值 0
	result, _ := strconv.Atoi("not-a-number")
	fmt.Println("忽略 error，result =", result) // 0，但来源不明

	// 正确写法：显式处理
	n, err := strconv.Atoi("42")
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}
	fmt.Println("正确处理，n =", n) // 42

	// map 访问：用双返回值判断 key 是否存在
	m := map[string]int{"a": 1}
	val, ok := m["b"]
	if ok {
		fmt.Println("存在，值为", val)
	} else {
		fmt.Println("key 不存在，零值为", val) // 0
	}
}

func main() {
	trapClosureFixed()
	trapMapConcurrency()
	trapIgnoreError()
}
