// go generate 演示：用 stringer 自动生成 String() 方法
// 对应文章第六节
//
// 前置：安装 stringer 工具
//   go install golang.org/x/tools/cmd/stringer@latest
//
// 运行代码生成：
//   go generate ./...
//
// 生成后运行：
//   go run .

package main

// Status 用户状态枚举
//
//go:generate stringer -type=Status
type Status int

const (
	Active   Status = iota // 活跃
	Inactive               // 非活跃
	Banned                 // 封禁
)

func main() {
	// 未运行 go generate 前，Status 打印出来是数字：0 1 2
	// 运行 go generate 后，stringer 生成 status_string.go，
	// Status 会自动实现 fmt.Stringer 接口，打印出可读名称

	statuses := []Status{Active, Inactive, Banned}
	for _, s := range statuses {
		// 运行 go generate 前输出：0, 1, 2
		// 运行 go generate 后输出：Active, Inactive, Banned
		println("状态值:", int(s), "→", s.String())
	}
}

// String 方法的占位实现（go generate 运行后会被 status_string.go 覆盖）
func (s Status) String() string {
	switch s {
	case Active:
		return "Active"
	case Inactive:
		return "Inactive"
	case Banned:
		return "Banned"
	default:
		return "Unknown"
	}
}
