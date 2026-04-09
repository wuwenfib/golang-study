# golang-study

Go 语言学习仓库。

## 环境

- Go 版本：go1.26.2（二进制位于 `C:\Program Files\Go\bin\go`）
- 模块：`example.com/golang-study`
- 平台：Windows 11，bash shell

## 运行代码

```bash
# 运行根目录示例
"/c/Program Files/Go/bin/go" run main.go

# 运行子目录示例（注意目录名含中文+空格，bash 需引号）
"/c/Program Files/Go/bin/go" run "/c/Users/1062176436/Desktop/golang/Go vs 我的语言/01_type_system/01_type_system.go"

# 运行测试
"/c/Program Files/Go/bin/go" test "./Go vs 我的语言/05_toolchain/..."
```

## 项目结构

```
golang/
├── main.go                          # Hello World 入口
├── go.mod
├── README.md
└── Go vs 我的语言/                   # 系列文章配套代码
    ├── 01_type_system/              # 零值、:= 声明、nil slice vs nil map
    ├── 02_packages/                 # import 规则、error 处理
    ├── 03_interface/                # 隐式接口、io.Writer
    ├── 04_common_traps/             # 闭包坑、sync.Map、error 忽略
    └── 05_toolchain/                # go fmt/vet/test 示例 + 单元测试
```

## 注意事项

- 目录 `Go vs 我的语言` 含中文和空格，bash 命令必须用引号包裹路径
- `git add .` 会因 `.claude/settings.local.json` 含 token 被拦截，改用 `git add <具体文件>`
- 推送用 token 内嵌 URL：`git remote set-url origin "https://wuwenfib:<TOKEN>@github.com/wuwenfib/golang-study.git"`
- `.claude/` 已加入 `.gitignore`，不会上传
