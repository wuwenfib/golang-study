// 接口基础：隐式实现、鸭子类型
// 对应文章第一节
//
// 运行：go run main.go

package main

import (
	"fmt"
	"math"
)

// ---- 定义接口 ----

type Writer interface {
	Write(p []byte) (n int, err error)
}

type Closer interface {
	Close() error
}

// 接口可以组合接口
type WriteCloser interface {
	Writer
	Closer
}

// ---- 具体类型：隐式满足接口，无需声明 ----

type File struct{ name string }

func (f *File) Write(p []byte) (int, error) {
	fmt.Printf("[File:%s] 写入 %d 字节\n", f.name, len(p))
	return len(p), nil
}

func (f *File) Close() error {
	fmt.Printf("[File:%s] 已关闭\n", f.name)
	return nil
}

// *File 自动满足 Writer、Closer、WriteCloser，不需要任何声明

// ---- 接口作为参数：多态 ----

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct{ Radius float64 }
type Rectangle struct{ Width, Height float64 }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

func printShapeInfo(s Shape) {
	fmt.Printf("面积=%.2f  周长=%.2f\n", s.Area(), s.Perimeter())
}

// ---- 类型断言 & 类型 switch ----

func describe(v any) {
	switch val := v.(type) {
	case string:
		fmt.Printf("string: %q (len=%d)\n", val, len(val))
	case int:
		fmt.Printf("int: %d\n", val)
	case Shape:
		fmt.Printf("Shape: 面积=%.2f\n", val.Area())
	default:
		fmt.Printf("unknown: %T = %v\n", val, val)
	}
}

func main() {
	fmt.Println("=== 接口基础 ===")

	// File 满足 WriteCloser
	f := &File{name: "data.txt"}
	var wc WriteCloser = f // 隐式满足，无需任何声明
	wc.Write([]byte("hello, Go"))
	wc.Close()

	fmt.Println()
	fmt.Println("=== 多态：同一函数处理不同类型 ===")
	shapes := []Shape{
		Circle{Radius: 3},
		Rectangle{Width: 4, Height: 5},
	}
	for _, s := range shapes {
		fmt.Printf("%T: ", s)
		printShapeInfo(s)
	}

	fmt.Println()
	fmt.Println("=== 类型断言 & 类型 switch ===")
	describe("hello")
	describe(42)
	describe(Circle{Radius: 1})
	describe(3.14)

	// 安全断言（不 panic）
	var v any = "world"
	if s, ok := v.(string); ok {
		fmt.Println("断言成功:", s)
	}
}
