# 示例代码索引

[模板 README](../assets/gin-service-template/README.md) 包含环境准备、HTTP 请求和 gRPC 调用命令。示例使用本地演示数据和请求中的用户 ID，未实现身份认证、库存或支付。新建独立项目时先看[初始化与裁剪](scaffolding.md)。

## 按任务定位源码

| 文件 | 关注点 |
| --- | --- |
| [cmd/api/main.go](../assets/gin-service-template/cmd/api/main.go) | 创建共享日志器、加载配置并接收退出信号 |
| [cmd/grpc/main.go](../assets/gin-service-template/cmd/grpc/main.go) | 单独启动 RPC，共享用例和拦截器，注入内存数据 |
| [internal/config/config.go](../assets/gin-service-template/internal/config/config.go) | YAML 加载、字段校验与日志级别解析 |
| [internal/infra/database/mysql.go](../assets/gin-service-template/internal/infra/database/mysql.go) | GORM 连接池、DSN 构造、Ping 与健康检查 |
| [internal/app/api.go](../assets/gin-service-template/internal/app/api.go) | 创建共享依赖、协调 HTTP 与 gRPC 的启动和停机 |
| [internal/server/http.go](../assets/gin-service-template/internal/server/http.go) | 创建、监听和关闭 HTTP 服务 |
| [internal/server/grpc.go](../assets/gin-service-template/internal/server/grpc.go) | 创建、监听和关闭 gRPC 服务，注册一元 RPC 访问日志拦截器 |
| [internal/svc/servicecontext.go](../assets/gin-service-template/internal/svc/servicecontext.go) | 保存共享日志器、运行配置、仓储接口和健康检查能力 |
| [internal/server/grpc/handler/user/profile.go](../assets/gin-service-template/internal/server/grpc/handler/user/profile.go) | 适配 gRPC 用户查询，传递请求上下文并映射状态码 |
| [internal/server/http/router/api.go](../assets/gin-service-template/internal/server/http/router/api.go) | 引擎、中间件、版本分组与模块路由注册 |
| [internal/server/http/router/user.go](../assets/gin-service-template/internal/server/http/router/user.go) | 用户模块路由 |
| [internal/server/http/router/order.go](../assets/gin-service-template/internal/server/http/router/order.go) | 订单模块路由 |
| [internal/server/http/router/health.go](../assets/gin-service-template/internal/server/http/router/health.go) | liveness/readiness/startup 探针 |
| [internal/server/grpc/interceptor/accesslog.go](../assets/gin-service-template/internal/server/grpc/interceptor/accesslog.go) | 记录一元 RPC 方法、状态码与耗时 |
| [pkg/middleware/gin/requestid.go](../assets/gin-service-template/pkg/middleware/gin/requestid.go) | `X-Request-ID` 的校验、生成、透传与响应头写入 |
| [pkg/middleware/gin/access_log.go](../assets/gin-service-template/pkg/middleware/gin/access_log.go) | 访问日志、跳过健康检查、注入 request_id |
| [pkg/middleware/gin/recovery.go](../assets/gin-service-template/pkg/middleware/gin/recovery.go) | panic 恢复与结构化 500 |
| [internal/server/http/handler/user/profile.go](../assets/gin-service-template/internal/server/http/handler/user/profile.go) | 路径参数、HTTP 响应结构与错误映射 |
| [internal/server/http/handler/order/create.go](../assets/gin-service-template/internal/server/http/handler/order/create.go) | JSON 请求结构、绑定校验与业务参数转换 |
| [internal/service/user/profile.go](../assets/gin-service-template/internal/service/user/profile.go) | 用户查询用例，不依赖 Gin 和 GORM |
| [internal/service/order/create.go](../assets/gin-service-template/internal/service/order/create.go) | 校验订单，调用订单仓储在事务内锁定用户行并保存订单 |
| [internal/store/user_cache.go](../assets/gin-service-template/internal/store/user_cache.go) | 可选 Redis 缓存，未命中时回源 MySQL 并写回 |
| [internal/store/user.go](../assets/gin-service-template/internal/store/user.go) | GORM 行映射、`ErrRecordNotFound` 到业务错误的转换 |
| [internal/store/order.go](../assets/gin-service-template/internal/store/order.go) | 订单与明细的事务写入、表映射与实体转换 |
| [migrations/001_create_user_order_tables.sql](../assets/gin-service-template/migrations/001_create_user_order_tables.sql) | 表结构与索引 |
| [docker-compose.yml](../assets/gin-service-template/docker-compose.yml) | 本地 MySQL 与初始化脚本挂载 |
