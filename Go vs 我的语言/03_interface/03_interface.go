// 接口：隐式实现，无需声明
// 对应文章第三节
package main

import (
	"fmt"
	"math"
)

// 定义接口——只要有 Area() float64 方法就自动满足
type Shape interface {
	Area() float64
	Describe() string
}

type Circle struct {
	Radius float64
}

type Rectangle struct {
	Width, Height float64
}

// Circle 实现 Shape（无需写 implements）
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Describe() string {
	return fmt.Sprintf("Circle(r=%.1f)", c.Radius)
}

// Rectangle 实现 Shape
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Describe() string {
	return fmt.Sprintf("Rectangle(%.1f×%.1f)", r.Width, r.Height)
}

// 接受任意满足 Shape 接口的类型
func printArea(s Shape) {
	fmt.Printf("%s  面积 = %.2f\n", s.Describe(), s.Area())
}

// io.Writer 风格演示：自定义类型满足标准库接口
type Logger struct {
	prefix string
}

// 只要有 Write([]byte)(int, error)，就满足 io.Writer
func (l Logger) Write(p []byte) (n int, err error) {
	fmt.Printf("[%s] %s", l.prefix, string(p))
	return len(p), nil
}

func main() {
	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 3, Height: 4},
	}
	for _, s := range shapes {
		printArea(s)
	}

	fmt.Println()

	// Logger 自动满足 io.Writer，可以传给任何接受 io.Writer 的函数
	log := Logger{prefix: "INFO"}
	fmt.Fprintln(log, "服务启动成功")
}
