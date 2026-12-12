# HTTP 接入

```text
internal/server/http/
├── router/
│   ├── api.go            # Gin 引擎和路由分组
│   ├── user.go           # 用户模块路由（路由增多时按业务拆分）
│   ├── order.go          # 订单模块路由
│   └── health.go         # liveness/readiness/startup 探针
├── handler/
│   ├── user/profile.go   # 用户资料接口及其请求、响应类型
│   └── order/create.go   # 创建订单接口
└── middleware/
    └── auth.go           # 服务特有的鉴权等中间件（按需）
```

可复用的日志与请求 ID 中间件放在 `pkg/middleware/gin/`（包名 `ginmiddleware`），不依赖 `internal`；服务特有的中间件留在 `internal/server/http/middleware/`。HTTP 路由和业务入口统一归入 `internal/server/http/`。`router/api.go` 创建 Gin 引擎，注册中间件和版本分组，模块路由在 `router/<module>.go` 中将 HTTP 方法和路径绑定到 Handler。`handler/<module>/` 提供 `gin.HandlerFunc`，负责解析输入、调用业务用例和映射响应。

- `*gin.Context` 留在 HTTP 层；向 Service 和 Store 传递 `c.Request.Context()`，保持超时和取消信号。
- 业务错误不包含 HTTP 状态码；在 Handler 或统一的 HTTP 错误处理中映射。沿用项目既有响应格式，不擅自把所有错误改成 HTTP 200。
- 身份校验可放在中间件；资源归属、业务权限和状态流转由业务层判断，不能只依赖路由是否挂载鉴权中间件。
- Service 决定业务流程与条件，用例专用的查询、跨表写入及存储事务封装在仓储层；Handler 不查库，Service 不持有或操作 GORM 事务对象，不为目录规范强行引入事务框架。
- 连接初始化、启动失败清理、HTTP 优雅关闭和资源释放由入口与 `app` 协调；业务包不调用 `os.Exit`。
- 启动日志在监听成功后输出：先 `net.Listen` 再 `Serve`，端口占用等错误直接返回；端到端测试以 `/readyz` 等就绪接口判断可用，不依赖固定等待时间。

处理请求 ID、访问日志和异常恢复时，见 [Gin 日志接入](gin-logging.md)。

## 单服务分层

- 单个 HTTP 服务中，`cmd/api` 加载配置并启动进程，`internal/app` 管理资源和服务生命周期，`internal/svc` 在启动时装配共享依赖。配置只读，连接由应用创建、复用和关闭。请求状态只在单次请求内传递。
- HTTP 请求沿 `router → handler → service → store` 流转。Router 注册路由和中间件，Handler 处理协议转换和错误映射，Service 执行业务规则。没有持久化需求时省略 Store。
- `*gin.Context` 和 HTTP 类型留在协议层。向下传递 `c.Request.Context()`，保留超时与取消。身份校验可由中间件完成，资源归属和业务权限由 Service 判断。
- Store 通过接口提供存储操作，封装查询、事务和行模型转换。Model 只表达业务概念，不依赖协议、ORM 或基础设施。
- Handler 和 Service 按业务模块拆包。紧密相关的实体共用一个 Model 包和一个 Store 包，独立业务域按相同边界拆分两者。跨模块协作由消费方定义所需能力。
