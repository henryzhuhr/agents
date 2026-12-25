# gRPC 代码生成

## 按需选取

- **没有自定义协议**（包括仅使用标准 gRPC Health）时省去模板的 `pkg/grpc/` 和相关 Makefile 目标。只消费其他模块发布的客户端时，直接依赖其生成包。
- **维护本地协议**时保留 [generate.go](../assets/go-app-skeleton/pkg/grpc/generate.go)、[generate.sh](../assets/go-app-skeleton/pkg/grpc/generate.sh)、[tools/](../assets/go-app-skeleton/pkg/grpc/tools/) 和实际契约及生成文件。保留目录层级，无需将工具模块加入应用的 `go.mod` 或 `go.work`。

## 生成与验证

1. 更新 `.proto` 的 `go_package` 和手写代码中的导入路径。不要直接替换生成文件内的描述符。
2. 按[模板说明](../assets/go-app-skeleton/README.md#重新生成协议)准备 protoc。首次从模板初始化时，在应用根目录运行 `go mod tidy` 和 `GOWORK=off go -C pkg/grpc/tools mod tidy`，分别生成校验文件；在独立项目中提交它们。在模块根目录运行 `go generate ./...` 或 `make generate`。只生成 gRPC 时运行 `make proto`。生成指令从包目录启动，脚本回到模块根目录以保持协议路径稳定。
3. 运行 `go mod tidy` 和 `go test ./...`，核对并提交协议及生成文件。在干净检出中再次生成，确认 `git status --porcelain -- pkg/grpc` 无输出，包含新增文件检查。
4. 裁剪后用[入口检查](acceptance.md)核对实际依赖，并检查应用的 `go.mod`。工具插件不应进入应用二进制。仅移除生成能力时可保留已生成代码和对应运行库。

升级插件时在 `pkg/grpc/tools/` 执行 `GOWORK=off go get -tool <插件包路径>@<版本>`（替换占位符），再执行 `GOWORK=off go mod tidy`。一并审查工具模块和重新生成的差异。
