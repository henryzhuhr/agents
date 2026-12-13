# 按需选择 Go 生成工具

只有在输入来源明确、重复工作较多且结果能自动验证时才引入生成器。模板仅实现了 [gRPC 协议生成](code-generation.md)。以下示例按需选用，创建项目时不批量安装。

## 先判断是否值得生成

| 需求 | 何时采用 | 何时省去 |
| --- | --- | --- |
| 整型枚举显示 | 日志和调试需要随常量更新的名称时用 [stringer](#枚举显示) | 少量固定文案可用显式映射。对外协议值不要依赖 Go 常量名 |
| 接口测试替身 | 多个测试需要校验调用次数、参数或顺序时用 [mockgen](#接口测试替身) | 单方法接口只需返回固定结果时，手写小型 fake 更直接 |
| 枚举解析与校验 | 同时需要文本解析、序列化或合法值验证时评估 go-enum，例如校验导入文件中的状态列 | 只需显示名称时选 stringer，同一类型避免重复生成方法 |
| 数据访问 | 大量同构查询可按权威输入选工具。已有 SQL 用 sqlc，已有表结构可用 GORM Gen，采用 Go schema 建模可用 Ent | 单个用户查询保留手写实现。不要为演示引入数据库连接或第二套模型 |
| API 文档 | 已用 go-swagger 注解维护接口时，可从模块根目录的生成文件执行 `//go:generate swagger generate spec -o swagger.json` | 已维护契约文件时从契约派生文档，避免反向覆盖。先确认目标规范版本 |
| 静态资源 | 原样嵌入用 `//go:embed assets/*`。需要前端构建或压缩时先生成产物，再嵌入 | 新项目通常省去 go-bindata，仅在维护原有生成接口时保留 |
| 自定义规则 | 多个包遵循同一套稳定的 Builder 或校验规则，现成工具无法表达时再用 [自定义生成器](#自定义生成器) | 单个结构体优先使用普通构造函数或校验函数 |

## 枚举显示

下面的命令在目标模块根目录执行。版本是示例，按项目 Go 版本选取。已有独立工具模块时沿用其隔离方式。

```sh
go get -tool golang.org/x/tools/cmd/stringer@v0.43.0
```

```go
//go:generate go tool stringer -type=State -output=state_string.go
type State int

const (
    Pending State = iota
    Ready
)
```

验证 `Ready.String()` 返回 `"Ready"`。如需稳定的协议值，单独测试序列化结果。

## 接口测试替身

在需要测试的模块中执行 `go get -tool go.uber.org/mock/mockgen@v0.6.0`。以下示例假定接口位于 `reader.go`，生成同包的 `reader_mock_test.go`，仅供测试编译。

```go
//go:generate go tool mockgen -source=$GOFILE -destination=reader_mock_test.go -package=$GOPACKAGE
type Reader interface {
    Lookup(id int64) (string, error)
}
```

在测试中用 `NewMockReader(gomock.NewController(t))` 创建替身。生成代码依赖 `go.uber.org/mock/gomock`，保留这项测试依赖。多个接口文件分别指定输出名，避免相互覆盖。

## 自定义生成器

例如在模块根目录的 Go 文件中调用项目自有程序。

```go
//go:generate go run ./internal/codegen -input=$GOFILE -pkg=$GOPACKAGE -line=$GOLINE
```

参数由自有程序定义。Go 传入当前文件名、包名和指令行号，工作目录为指令所在包。可用 `go/parser` 和 `go/ast` 读取声明，按稳定顺序输出并用 `go/format` 格式化。排除已生成文件，避免重复生成时读回自己的输出。

## 工程约定

- `go generate` 不自动启动 shell。涉及管道或多步操作时显式调用脚本。表结构生成优先使用可重建的开发库，凭据由运行环境提供，不写入指令或仓库。
- `go build` 和 `go test` 不会触发生成。默认提交构建和测试所需的生成源码，连同输入及工具版本一起审查。若选择不提交，须在本地和 CI 构建前显式生成。
- 在干净检出中执行 `go generate ./...` 和 `go test ./...`，核对 `git status --porcelain`，再生成一次确认无漂移。移除工具时一并清理对应指令和工具声明，运行 `go mod tidy` 并检查入口依赖。
