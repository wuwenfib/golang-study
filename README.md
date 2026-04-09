# golang-study

个人 Go 语言学习与练习目录。

## 环境要求

- [Go](https://go.dev/dl/) 1.26 或更高（本仓库 `go.mod` 中声明为 `go 1.26`）

安装后可在终端执行：

```bash
go version
```

若提示找不到 `go`，请**新开一个终端**或重启编辑器，以便加载更新后的系统 PATH。

## 快速开始

在本目录下执行：

```bash
go run .
```

编译为可执行文件：

```bash
go build -o hello.exe .
```

## 目录说明

| 文件 / 目录 | 说明 |
|-------------|------|
| `go.mod` | 模块定义，当前模块路径为 `example.com/golang-study` |
| `main.go` | 入口示例（`package main`） |
| `.gitignore` | 忽略构建产物等 |

## 常用命令

```bash
go fmt ./...      # 格式化
go vet ./...      # 静态检查
go test ./...     # 运行测试（有测试文件时）
go doc 包或符号    # 查看文档，例如 go doc fmt.Println
```

## 修改模块名（可选）

若将来要放到 GitHub 等仓库，可把 `go.mod` 第一行改为你的路径，例如：

```text
module github.com/你的用户名/golang-study
```

然后按需调整 import 路径即可。
