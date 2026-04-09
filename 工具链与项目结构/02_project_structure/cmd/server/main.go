// 标准项目结构演示 - 程序入口
// 对应文章第二节
//
// 运行（在 02_project_structure 目录下）：
//   go run ./cmd/server
//
// 结构说明：
//   cmd/server/main.go        → 入口，只做依赖组装
//   internal/handler/         → HTTP 处理层（外部模块无法 import）
//   internal/service/         → 业务逻辑层（外部模块无法 import）
//   internal/repository/      → 数据访问层（外部模块无法 import）
//
// 关键点：internal/ 是编译器强制的访问控制，不是约定俗成
// 外部模块尝试 import internal/ 会直接报编译错误

package main

import (
	"fmt"

	"example.com/project-structure/internal/handler"
	"example.com/project-structure/internal/repository"
	"example.com/project-structure/internal/service"
)

func main() {
	// 依赖组装：main 负责把各层串起来
	repo := repository.New()
	svc := service.New(repo)
	h := handler.New(svc)

	fmt.Println("=== 标准项目结构演示 ===")
	h.HandleGetUser(1)
	h.HandleGetUser(2)
	h.HandleGetUser(999) // 不存在的用户
}
