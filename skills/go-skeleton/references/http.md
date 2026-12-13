# HTTP 接入

[路由入口](../assets/gin-service-template/internal/server/http/router/api.go)负责组装 Gin 引擎。新建项目先按[日志基线](scaffolding.md#新项目日志基线)装配公共中间件。框架诊断与请求关联见 [Gin 日志](gin-logging.md)。

## 用户查询路径

| 位置 | 职责 |
| --- | --- |
| `internal/server/http/router/` | 注册路由和探针。只有业务路由增多时才按模块分文件 |
| `internal/server/http/handler/user/profile.go` | 解析 ID，将用户或错误映射为 HTTP 响应 |
| `internal/service/user/profile.go` | 校验业务输入，沿用上游期限，通过 Reader 查询 |
| `internal/store/memory/` 或 `internal/store/user.go` | 从选定的数据源取得用户，向上返回业务模型 |

`*gin.Context`、请求参数、响应类型留在 HTTP 边界。向下传递 `c.Request.Context()`。鉴权中间件按需放在 `internal/server/http/middleware/`，资源归属与业务权限由用例判断。沿用已有项目的[状态码契约](rest.md)和错误响应格式。

## 提取内存查询示例

在[日志基线](scaffolding.md#新项目日志基线)之上，只取下列代码和对应测试。

- HTTP 服务使用 `internal/server/http.go` 和 `internal/server/http/`。共享依赖取 `internal/svc/` 和 `internal/diagnostic/`。
- 查询使用 `internal/service/user/`、`internal/model/user.go` 和 `internal/store/memory/`。
- 在 `cmd/api` 创建日志器，向 `server.NewHTTP` 传入监听地址和 `&svc.ServiceContext{Logger: log, Users: memory.DemoUsers()}`。省略 Health 时就绪探针直接返回成功。入口处理监听、信号与限时停机。

无需复制完整的 `internal/app`、后端配置或双协议入口测试。用实际生成的入口验证启动和退出，再做[依赖检查](acceptance.md)。

## 生命周期

先绑定监听器再输出启动日志。设置请求头、读取、写入与空闲超时，给处理和回包留出时间。用真实就绪请求验证服务，停机时先停止接收请求，再限时等待在途查询。具体见[应用装配](assembly.md)。
