// 接口底层：iface 结构、nil 陷阱、空接口
// 对应文章第二节
//
// 运行：go run main.go

package main

import (
	"fmt"
	"unsafe"
)

// ---- iface 结构演示 ----

type Animal interface {
	Sound() string
}

type Dog struct{ Name string }

func (d *Dog) Sound() string { return "Woof" }

// ---- nil 接口 vs 接口包含 nil 指针（经典陷阱）----

// 返回接口类型时，nil 指针被包装成非 nil 接口
func getAnimal(want bool) Animal {
	var d *Dog // nil 指针
	if want {
		d = &Dog{Name: "Rex"}
	}
	return d // ⚠️ 即使 d==nil，返回的 Animal 接口也不等于 nil
}

// 正确写法：明确返回 nil 接口
func getAnimalFixed(want bool) Animal {
	if want {
		return &Dog{Name: "Rex"}
	}
	return nil // 直接返回 nil 接口
}

// ---- 接口大小：永远是两个指针 ----

type Tiny interface{ M() }
type BigStruct struct{ data [1024]byte }

func (b *BigStruct) M() {}

func showIfaceSize() {
	var t Tiny = &BigStruct{}
	fmt.Printf("接口变量大小：%d 字节（固定两个指针：类型信息 + 数据指针）\n",
		unsafe.Sizeof(t))
	fmt.Printf("BigStruct 大小：%d 字节\n", unsafe.Sizeof(BigStruct{}))
	// 接口本身只有 2×8=16 字节，不管实际类型多大
}

func main() {
	fmt.Println("=== iface 两指针结构 ===")
	showIfaceSize()

	fmt.Println()
	fmt.Println("=== nil 接口 vs 接口含 nil 指针（陷阱）===")

	a1 := getAnimal(false)
	fmt.Printf("getAnimal(false) == nil : %v  ← 预期 true，实际 false！\n", a1 == nil)
	// 接口不是 nil，因为 itab（类型信息）不为空，调用 Sound() 会 panic

	a2 := getAnimalFixed(false)
	fmt.Printf("getAnimalFixed(false) == nil : %v  ← 正确\n", a2 == nil)

	a3 := getAnimalFixed(true)
	fmt.Printf("getAnimalFixed(true).Sound() : %s\n", a3.Sound())

	fmt.Println()
	fmt.Println("=== 空接口 any ===")
	values := []any{42, "hello", true, []int{1, 2, 3}, &Dog{Name: "Buddy"}}
	for _, v := range values {
		fmt.Printf("  类型：%-20T 值：%v\n", v, v)
	}
}
