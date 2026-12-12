# 多场景交付验收

在独立临时目录按需生成下列项目。以用户需求作为输入，保留每个项目实际的构建和测试结果。在目标 module 根目录用 sh 调用 [入口检查脚本](../scripts/check-entry.sh)，参数依次是 main 包和需要排除的导入路径前缀。脚本检查完整编译依赖、构建临时二进制并执行入口包测试。另运行 go test ./... 覆盖内部包。

| 场景 | 需验证的行为 |
| --- | --- |
| CLI | 管道输入，成功与非法参数退出码，输出和诊断分离 |
| Worker | 停止接收、任务取消、有限重试和资源回收 |
| 纯 gRPC | 本地 TCP 客户端调用成功和错误场景，排除 Gin 和数据库客户端 |
| net/http REST | 用真实路由验证状态码，排除 Gin |
| Gin REST | 校验 RequestID、访问日志、panic 恢复和停机 |
| 双协议 | 两个入口共用业务用例，任一端口占用时释放另一监听器 |
| auth + order | 分别构建运行，禁止导入兄弟应用和越权访问数据，验证单独停机 |
| API + Worker + CLI | 分别构建并检查依赖，工具不因复用业务逻辑而编译服务端框架 |

例如将 CHECK 设为脚本的绝对路径后，按实际入口选择命令。

```sh
sh "$CHECK" ./cmd/grpc github.com/gin-gonic/gin gorm.io github.com/redis github.com/go-sql-driver
sh "$CHECK" ./cmd/order "$(go list -m)/app/auth"
```

脚本分别报告构建和入口测试。没有测试或全部跳过时显示 `SKIP tests`，保留成功的构建结果。依赖越界、构建失败或测试失败时退出码非零。测试数量包括子测试。构建通过只证明当前平台和构建标签下的依赖可用。没有实际运行的场景单独标明。

修改脚本后运行 `sh scripts/check-entry_test.sh`（在 Skill 根目录），覆盖无测试、全跳过、成功、失败和禁用依赖。
