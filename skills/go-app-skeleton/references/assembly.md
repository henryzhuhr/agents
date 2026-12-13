# 应用装配

单个入口可以直接管理生命周期。双协议或依赖较多时，将装配和关闭放到 `internal/app`。独立服务按[多服务布局](monorepo.md)组织，工具和后台任务按[可执行程序](commands.md)组织。

## 启动参数

- 配置文件用 `-config` 指定。入口提供默认路径，向[加载器](../assets/go-app-skeleton/internal/config/config.go)传入选定路径。文件路径不从环境变量读取。相对路径按进程工作目录解析，读取或校验失败时退出。
- [API 示例](../assets/go-app-skeleton/README.md#启动配置)默认读取 `configs/config.yaml`，一次只加载一份 YAML。项目确需同时读取不同用途的文件时，为各文件设置独立参数和默认路径，例如 `-config` 与 `-log-config`，分别校验。
- 单个选项可按需支持环境变量。优先使用显式参数，其次是非空环境变量，最后是默认值。只有少量参数的程序可直接参考[独立 gRPC 入口](../assets/go-app-skeleton/cmd/grpc/main.go)，无需引入配置文件。

## 启动与停机

- [cmd/api](../assets/go-app-skeleton/cmd/api/main.go) 加载单份 YAML，创建日志器，接收进程信号。配置错误只记录位置和错误类别，避免把解析器返回的原值写入日志。
- [app.New](../assets/go-app-skeleton/internal/app/api.go) 只初始化已启用的[外部资源](infrastructure.md)。后续步骤失败时释放已创建的资源。所有监听器绑定成功后才启动服务。
- 关闭时停止接收请求，在同一截止时间内并行排空 HTTP 和 gRPC，再逆序释放资源，最后关闭日志。不要在库中调用 `os.Exit`。

## 配置与依赖注入

[ServiceContext](../assets/go-app-skeleton/internal/svc/servicecontext.go) 只保存 HTTP 处理器使用的日志器、用户读取接口和可选的健康检查。请求上下文由 Handler 传给当前用例，不保存在共享对象中。

- 启动配置由装配层读取。按需传入对应的配置段，避免把数据库凭据等整份配置传给 Handler。
- 在消费方定义需要的行为。HTTP 入口使用 `userservice.NewProfileService(c.Request.Context(), svcCtx.Users)`。独立 gRPC 直接注入同一个 Reader 接口，无需导入完整应用。
- [资源装配](../assets/go-app-skeleton/internal/app/resources.go)选择实现。省略 MySQL 时使用内存，明确启用 MySQL 后的连接或查询故障要向上传递，不能用示例数据掩盖错误。
