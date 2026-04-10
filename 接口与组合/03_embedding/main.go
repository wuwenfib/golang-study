// 组合：结构体嵌入代替继承
// 对应文章第三节
//
// 运行：go run main.go

package main

import "fmt"

// ---- 基础嵌入：方法和字段自动提升 ----

type Animal struct {
	Name string
}

func (a Animal) Breathe() {
	fmt.Printf("%s 正在呼吸\n", a.Name)
}

func (a Animal) Describe() string {
	return fmt.Sprintf("Animal(%s)", a.Name)
}

type Dog struct {
	Animal        // 嵌入，不是字段名
	Breed  string
}

func (d Dog) Bark() {
	fmt.Printf("%s 说：汪！\n", d.Name) // 直接访问提升的字段
}

// 方法覆盖：外层优先
func (d Dog) Describe() string {
	return fmt.Sprintf("Dog(%s, %s, %s)", d.Name, d.Breed, d.Animal.Describe())
}

// ---- 多层嵌入 ----

type ServiceDog struct {
	Dog
	Job string
}

func (s ServiceDog) Introduce() {
	fmt.Printf("我是 %s，品种 %s，职责：%s\n", s.Name, s.Breed, s.Job)
}

// ---- 嵌入实现接口 ----

type Speaker interface {
	Speak() string
}

type Base struct{ Msg string }

func (b Base) Speak() string { return b.Msg }

type Wrapper struct {
	Base // 嵌入后，Wrapper 自动满足 Speaker 接口
	Extra string
}

// ---- 嵌入接口：构造装饰器 / mock ----

type Logger interface {
	Log(msg string)
}

type ConsoleLogger struct{}

func (c ConsoleLogger) Log(msg string) {
	fmt.Println("[LOG]", msg)
}

// 嵌入接口：只覆盖需要的方法，其余委托给内部实现
type PrefixLogger struct {
	Logger
	Prefix string
}

func (p PrefixLogger) Log(msg string) {
	p.Logger.Log(fmt.Sprintf("[%s] %s", p.Prefix, msg))
}

// ---- 多嵌入冲突 ----

type A struct{}
type B struct{}

func (A) Hello() string { return "A.Hello" }
func (B) Hello() string { return "B.Hello" }

type C struct {
	A
	B
}

func main() {
	fmt.Println("=== 基础嵌入：方法字段提升 ===")
	d := Dog{Animal: Animal{Name: "Rex"}, Breed: "Husky"}
	d.Breathe()  // 提升自 Animal
	d.Bark()     // Dog 自己的方法
	fmt.Println("d.Describe():", d.Describe())
	fmt.Println("d.Animal.Describe():", d.Animal.Describe())
	fmt.Printf("d.Name=%s  d.Breed=%s\n", d.Name, d.Breed)

	fmt.Println()
	fmt.Println("=== 多层嵌入 ===")
	sd := ServiceDog{Dog: Dog{Animal: Animal{Name: "Max"}, Breed: "德牧"}, Job: "导盲"}
	sd.Introduce()
	sd.Breathe() // 从 Animal 提升两层
	sd.Bark()    // 从 Dog 提升一层

	fmt.Println()
	fmt.Println("=== 嵌入自动满足接口 ===")
	w := Wrapper{Base: Base{Msg: "hello from base"}, Extra: "extra"}
	var s Speaker = w // Wrapper 通过嵌入自动满足 Speaker
	fmt.Println(s.Speak())

	fmt.Println()
	fmt.Println("=== 嵌入接口构造装饰器 ===")
	base := ConsoleLogger{}
	decorated := PrefixLogger{Logger: base, Prefix: "INFO"}
	decorated.Log("服务启动")

	fmt.Println()
	fmt.Println("=== 多嵌入冲突：必须显式指定 ===")
	c := C{}
	// c.Hello() // 编译报错：ambiguous selector c.Hello
	fmt.Println(c.A.Hello())
	fmt.Println(c.B.Hello())
}
