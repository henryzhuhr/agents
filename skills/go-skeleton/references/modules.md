# 模块边界

- **Handler 和 Service 按业务拆包**。用户模块的 HTTP 和 gRPC Handler 分别在 `server/http/handler/user/` 和 `server/grpc/handler/user/`，业务用例共用 `service/user/`。订单等模块在实际提供的协议下建立对应 Handler 包。存储访问由 Service 调用仓储接口。
- **文件按职责命名**：Handler 和 Service 子包内按具体功能或用例命名文件，如 `server/http/handler/user/profile.go`、`server/http/handler/order/create.go`；目录已表达所属层和模块，文件名不再重复包名，例如用 `app/api.go`、`server/http/router/api.go`，而不是 `app/app.go`、`router/router.go`。相关接口可按职责聚合，不要求每个 HTTP 路由各建一个文件，两层的文件也不必机械一一对应。
- **HTTP 类型就近维护**：请求和响应类型放在对应 Handler 功能文件中；确有共享需求时在该业务子包内提取类型文件，不默认建立集中式 `dto` 目录。已有项目使用 DTO 包时，按现行约定处理。
- **类型与构造函数体现业务用例**。Service 类型和构造函数按具体职责命名，例如 `user.ProfileService` 与 `user.NewProfileService`，以及 `order.CreateService` 与 `order.NewCreateService`。Handler 构造函数也可以体现对应功能，如 `NewProfileHandler`。装配处可用 `userhandler`、`userservice` 等导入别名区分同名包。
- **模块间通过能力接口协作**。订单用例需要查询用户状态时，在 `service/order` 内定义它消费的小接口（如 `UserReader`），由 `app` 装配后通过构造参数注入，避免 `svc` 反向导入业务 Service；不调用其他模块的 Handler，不引入循环导入。不要与仓储接口混用：仓储接口描述存储能力，放在 store 包并汇入 `svcCtx.Store`；跨模块服务能力定义在消费方。
- **统一装配和路由**：`app` 装配各模块，`router` 注册模块路由；`config`、`infra` 与各协议的中间件按用途复用，不为每个模块重复维护连接。

## 业务模型的组织

在单一业务域或模块彼此紧密相关时，`internal/model/` 和 `internal/store/` 各自使用一个包。Model 按实体或值对象分文件，Store 按表或紧密表组分文件。示例中订单依赖用户，因此两个目录都采用单包。

```text
internal/model/
├── user.go          # 用户实体
├── order.go         # 订单实体
└── order_item.go    # 订单明细实体
```

- 存在多个职责独立、边界清晰的业务模块时，Model 和 Store 按相同的模块名一起拆包。例如账户与计费独立时，使用 `model/account/` 对应 `store/account/`，`model/billing/` 对应 `store/billing/`。仓储子包按实际存储需求创建。
- 文件名表达实体或值对象，不按 `create.go`、`query.go` 等接口动作拆分；同一实体的查询、创建和修改共用其业务定义，HTTP 请求与响应仍留在接口边界。
- `model` 不反向依赖 Handler、Service、Store 或 `infra`。数据库专用行结构与 ORM 映射仍优先留在 Store 中，不因拆包将协议或存储细节搬入业务模型。

Store 的按表命名、GORM 映射和事务边界见 [Store 仓储规范](store.md)。

## 命名与规模演进

- Go 包名采用简短的小写词，避免下划线和无意义复数；文件使用 `snake_case.go`。
- 不默认创建 `utils`、`common`、`base` 等杂物包；共享能力按用途命名，并放在最小合理作用域。
- 应用私有代码优先放 `internal`。只有确实需要被其他模块导入且准备维护其 API 时，才建立对外包；不默认创建 `pkg`。
- 已有项目采用 `internal/user/{handler,service,store}/` 等按业务聚合的布局时，先遵循其现行约定；用户要求统一布局后再规划迁移。新项目使用上述分层规则，Model 与 Store 随业务边界一起调整。
- 同包内拆文件只影响代码组织。进一步拆包时，按职责和依赖关系划分，避免循环导入。
- 单一服务默认一个 Go module；多入口可以新增 `cmd/worker` 等目录。只有独立发布或依赖隔离确有需求时才拆多 module，不因存在多个入口就引入 `go.work`。

## 已有项目迁移

先列出“现有路径 → 目标路径 → 原因”，再按业务模块迁移并同步 import、构造函数及受影响的构建和部署入口。保持接口路径、响应格式和业务行为不变；如需改变，单独说明并遵循用户任务范围。

不要仅为统一名称将既有 `controller` 全量重命名为 `handler`，也不要同时保留两套承担相同职责的目录。与仓库现行规则冲突时优先遵循仓库规则，并说明差异。
