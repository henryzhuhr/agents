# gin-service-template

Go/Gin 分层 API 示例。一个进程提供 Gin HTTP 和可选的 gRPC 用户查询，共享 Service、Store 和 MySQL。

## 目录

```text
cmd/api/main.go                  # HTTP 与可选 gRPC 进程入口
cmd/grpc/main.go                 # 独立 gRPC 进程入口
pkg/grpc/user/v1/                     # Protobuf 契约与生成的 Go 代码
pkg/logger/                     # slog 公共初始化、Context 字段和生命周期
pkg/logger/handler/             # zap 实现 slog.Handler
pkg/logger/adapter/gin.go       # Gin 框架诊断日志接入 slog
internal/server/grpc/handler/user/profile.go       # gRPC 注册、用户查询与错误映射
internal/app/api.go              # 共享依赖装配、协调服务生命周期
internal/server/http.go          # 创建、监听和关闭 HTTP 服务
internal/server/grpc.go          # 创建、监听和关闭 gRPC 服务
internal/config/config.go        # YAML 配置加载；MySQL 参数初始化时校验
internal/infra/resource.go       # 客户端访问、资源关闭和可选健康探测
internal/infra/resources.go      # 多个资源的登记、探测和逆序关闭
internal/infra/database/mysql.go # MySQL 连接池、DSN 构造与 Ping
internal/infra/cache/redis.go    # 可选 Redis 客户端
internal/infra/mq/kafka.go       # 可选 Kafka 客户端
internal/infra/mq/rabbitmq.go    # 可选 RabbitMQ 连接
internal/server/http/router/api.go           # 引擎、中间件与模块路由注册
internal/server/http/router/user.go          # 用户模块路由
internal/server/http/router/order.go         # 订单模块路由
internal/server/http/router/health.go        # liveness/readiness/startup 探针
internal/server/http/handler/                # HTTP 输入输出与错误映射
pkg/middleware/gin/requestid.go # X-Request-ID 生成与透传
pkg/middleware/gin/access_log.go # 访问日志
pkg/middleware/gin/recovery.go  # panic 恢复与结构化 500
internal/server/grpc/interceptor/accesslog.go # 一元 RPC 访问日志
internal/service/                # 业务用例
internal/store/             # GORM 表映射、仓储接口与实现
internal/model/                 # 业务模型
internal/svc/servicecontext.go   # 共享依赖装配
configs/config.example.yaml      # YAML 配置示例
migrations/                      # 生产结构迁移
docker-compose.yml               # 本地 MySQL 与可选基础设施 profiles
```

## 启动

1. 启动 MySQL。首次初始化空数据目录时，[初始化脚本](scripts/init-mysql.sh) 按文件名依次执行 `migrations/*.sql`，再执行 `seeds/dev/*.sql`。保留脚本的非可执行权限，MySQL 镜像会在入口进程中加载它。

```bash
docker compose up -d --wait
```

2. 复制配置并按需修改 `configs/config.yaml`：

```bash
cp configs/config.example.yaml configs/config.yaml
go run ./cmd/api
```

默认读取 `configs/config.yaml`，可通过 `CONFIG_FILE` 指定其他路径。HTTP 默认监听 `127.0.0.1:8080`。示例配置启用 gRPC，监听 `127.0.0.1:9090`，本地演示使用明文连接。启动时检查已启用的基础设施和监听地址。退出时给 HTTP 请求和 RPC 共用最多 15 秒的优雅停机窗口，再逆序关闭基础设施资源。

### 可选基础设施

按需选择 Compose profile，并取消 `configs/config.yaml` 中对应配置段的注释。以下命令启动全部可选依赖。

```bash
docker compose --profile redis --profile kafka --profile rabbitmq up -d --wait
```

| 配置段 | Compose 宿主机地址 | 空配置段使用的客户端默认值 |
| --- | --- | --- |
| `infra.redis` | `redis://127.0.0.1:16379/0` | `redis://127.0.0.1:6379/0` |
| `infra.kafka` | `127.0.0.1:19092` | `127.0.0.1:9092` |
| `infra.rabbitmq` | `amqp://gin:gin-local@127.0.0.1:5673/` | `amqp://127.0.0.1:5672/`（驱动默认账户） |

Redis 和 Kafka 的 `ping_timeout`、RabbitMQ 的 `connect_timeout` 均默认 3 秒。省略配置段或设为 `null` 时禁用，`{}` 表示启用并使用客户端默认值。Compose 账号和端口用于本地开发。应用初始化这些客户端并检查就绪状态，可按用例通过 `Client()` 注入缓存、发布者或消费者。适配器示例见 [基础设施接入示例](../../references/infrastructure.md)。

Redis 的 `mode` 可选 `standalone`、`cluster` 或 `sentinel`，默认 `standalone`。单节点通过 `url` 配置，Cluster 通过 `addrs` 配置种子节点，Sentinel 还需要 `master_name`。Cluster 不支持选择非零 DB。集群就绪检查使用客户端 PING；服务需要检查全部主节点时应自行扩展探测策略。

MySQL 集群通过 `infra.mysql.host` 和 `port` 指向代理或集群入口，由入口负责主节点选择和故障切换。Kafka 的 `brokers` 支持多个种子节点。RabbitMQ 可以配置 `url` 连接单节点或代理，也可以配置 `urls` 按顺序尝试多个节点。断线后资源管理器按相同顺序在后台重连，AMQP 握手成功前就绪检查失败。使用方需重新调用 `Client()` 获取新连接并重建 Channel 和消费者。

用户查询默认直接访问 MySQL。将 `user.cache_enabled` 设为 `true` 并配置 `infra.redis` 后，用户查询先读取 `user:profile:<id>`。缓存未命中时查询 MySQL，成功后写入五分钟缓存。Redis 读写各自最多使用 50 ms，且不超过请求剩余时间的四分之一，重试计入同一预算。读取故障时记录警告并用原请求上下文查询 MySQL，跳过本次写回。写回失败仍返回查询结果，用户不存在时不写缓存。此时 Redis 属于可降级依赖，运行时故障不影响 `/readyz`；不启用用户缓存时，已配置的 Redis 默认作为关键依赖。MySQL 和已配置的 Kafka、RabbitMQ 默认是关键依赖。根据实际业务在 `app` 调整资源登记策略；所有配置的资源启动时仍须连接成功，可降级不代表支持离线启动。

## 请求示例

```bash
curl -i http://127.0.0.1:8080/livez
curl -i http://127.0.0.1:8080/readyz

curl -i http://127.0.0.1:8080/api/v1/users/1

curl -i -X POST http://127.0.0.1:8080/api/v1/orders \
  -H 'Content-Type: application/json' \
  -d '{"user_id":1,"items":[{"sku":"BOOK-001","quantity":2}]}'
```

`002_seed_demo_user.sql` 预置了用户 `1 / Alice`。用户不存在返回 404。订单数据库操作共用 3 秒的 Context 超时，上游期限更短时沿用上游期限。订单事务将 MySQL 会话的 InnoDB 行锁单次等待时间限制为最多 2 秒，保留已有的更短设置，连接归还前恢复原值。创建订单时在事务内用 `SELECT ... FOR SHARE` 锁定用户行，用户不存在则回滚并返回 404，不触发数据库错误告警。请求体不合法、SKU 去除首尾空白后为空或超过 64 个 Unicode 码点、quantity 超出 INT 范围或 items 超过 100 条返回 400；请求体超过 1 MiB 返回 413。

`/livez` 和 `/startupz` 只表示进程已启动，`/readyz` 使用两秒的总超时检查已登记的关键资源，并返回 200 或 503；可降级资源不参与检查。`/healthz` 是 liveness 别名。

### gRPC 用户查询

在示例项目根目录使用 `grpcurl` 和本地 proto 调用：

```bash
grpcurl -plaintext -import-path . -proto pkg/grpc/user/v1/user.proto \
  -d '{"id":"1"}' 127.0.0.1:9090 user.v1.UserService/GetProfile
```

用户 `1` 返回 `{"id":"1","name":"Alice"}`。ID 为零返回 `InvalidArgument`，用户不存在返回 `NotFound`。HTTP 用户查询也调用同一个 `ProfileService`。

提供 RPC 的服务统一维护 `.proto` 和生成代码。其他 Go 服务依赖该模块的发布版本，直接导入 `pkg/grpc/user/v1`，用 `userv1.NewUserServiceClient(conn)` 创建客户端，无需在调用方复制 proto 或生成代码。示例的模块路径是 `example.com/gin-layout`，对外发布时请将模块与 proto 的 `go_package` 一起换成实际可拉取的路径，再重新生成代码。

修改 proto 后，在示例项目根目录运行 `make proto`。生成时需要将 `protoc`、`protoc-gen-go v1.36.11` 和 `protoc-gen-go-grpc v1.5.1` 加入 `PATH`。仓库包含生成的 Go 文件，运行示例只需 Go。

```bash
make proto
```

默认递归查找 `pkg/grpc/` 下的 `.proto` 文件，并在各源文件所在目录生成 Go 代码。使用 `api/proto/` 布局时，运行 `make proto PROTO_DIR=api/proto`。

## 配置

配置只接受单份 YAML 文档，未知字段或追加的第二份文档会导致启动失败。默认路径为 `configs/config.yaml`，可用 `CONFIG_FILE` 指定其他文件。`configs/config.yaml` 不提交，`configs/config.example.yaml` 是脱敏示例。

在项目根目录运行 `make lint`，使用 golangci-lint v2 执行静态检查、gofmt 和 import 分组检查。运行 `make fmt` 自动格式化，import 按标准库、第三方依赖、本模块分组。

| YAML 字段 | 必填 | 说明 |
| --- | --- | --- |
| `http.addr` | 否 | HTTP 监听地址，默认 `127.0.0.1:8080` |
| `grpc.addr` | 否 | gRPC 监听地址，示例为 `127.0.0.1:9090`。省略或留空时只启用 HTTP |
| `user.cache_enabled` | 否 | 用户查询是否使用 Redis 缓存，默认 false；启用时必须配置 `infra.redis` |
| `infra.mysql.host` / `infra.mysql.port` | 仅 host 必填 | 端口省略或为 0 时默认 3306，Compose 宿主机映射为 3307 |
| `infra.mysql.user` / `infra.mysql.password` | 仅 user 必填 | 数据库账号，密码允许为空 |
| `infra.mysql.database` | 是 | 数据库名 |
| `infra.mysql.params` | 否 | 驱动参数，如 `charset: utf8mb4` |
| `infra.mysql.pool.*` | 否 | `max_open_conns`、`max_idle_conns`、`conn_max_lifetime`、`ping_timeout` 不接受负值，零值使用默认配置 |
| `log_level` | 否 | 日志级别：`debug`、`info`、`warn`、`error`，默认 `info` |

DSN 由 `internal/infra/database` 根据上述字段构造。YAML 使用严格字段校验，未知字段会导致启动失败。`database.NewMySQL` 校验必填项、补全端口和连接池默认值，返回 `infra.Resource[*gorm.DB]`。应用通过 `Client()` 注入共享连接，并将 MySQL 和其他启用的资源交给 `infra.Resources` 探测和关闭。`docker-compose.yml` 中的 `root/root` 与固定端口仅用于本地开发，生产环境通过部署配置注入真实凭据。

## 日志与错误响应

- 日志库配置、初始化、Context 字段与 Gin 接入示例见 [pkg/logger 使用说明](pkg/logger/README.md)。
- 入口通过 `pkg/logger.New` 创建 zap 支持的 `slog.Logger`，默认以 JSON 输出到 stderr，启用原始调用位置；退出及启动失败时刷新并关闭日志。业务仅依赖 `log/slog`。
- Gin 使用 `gin.New()` 和 `pkg/middleware/gin` 的 RequestID、AccessLog、Recovery；入口通过 `adapter.NewGin` 创建适配器，并在创建引擎前显式绑定 Gin 的全局回调和 writer，将调试及错误输出接入 slog（`component: gin`）。全局钩子只在进程初始化时设置。
- HTTP、gRPC 与基础设施诊断日志共用应用日志处理器，由 `log_level` 控制输出。客户端日志通过 `component` 标注资源，GORM 隐藏 SQL 文本和驱动错误原文，查询失败的诊断仅在 Debug 下显示。协议入口统一输出一次 Error 和可排查的错误摘要。
- 每个 HTTP 响应带 `X-Request-ID`：合法入站值会透传，否则自动生成；访问、错误、缓存降级和查询诊断日志都通过请求上下文关联该 ID。
- 访问日志由 `pkg/middleware/gin/access_log.go` 输出，包含 method/path/status/latency/request_id，跳过健康检查，不记录 query。未匹配的请求（包括未注册的尾斜杠路径）仍记录请求 ID，访问日志和 panic 日志的 path 统一使用 `<unmatched>`。
- 400/404 等预期错误不写结构化 `Error` 日志，但访问日志仍会记录；需要排查时在 Handler 中临时增加 `Debug` 日志。
- 500/未知错误和就绪检查失败（503）以 `Error` 记录 `request_id`、method、path、status、error；panic 由 `pkg/middleware/gin/recovery.go` 捕获并返回统一 JSON 500。
- 一元 RPC 的 AccessLog 在 Recovery 外层，记录完整方法名、最终 gRPC 状态码及耗时。Recovery 捕获同一 goroutine 中的处理器 panic，记录错误和堆栈，客户端只收到通用的 Internal 错误。拦截器与 HTTP 中间件使用同一个 `ServiceContext.Logger`。
- 错误响应在 Handler 中直接映射；多个 Handler 重复相同日志字段时再提取公共函数。
- 完整规范见 [日志打印规范](../../references/logging.md)。

## 数据库

- `migrations/001_create_user_order_tables.sql` 创建 `t_user`、`t_order`、`t_order_item`。
- `migrations/003_check_order_item_quantity.sql` 要求明细数量大于零。升级前用 `SELECT id, quantity FROM t_order_item WHERE quantity <= 0` 查出异常记录，按业务规则修复后再执行。
- `seeds/dev/002_seed_demo_user.sql` 仅预置本地示例用户；生产环境不要执行。
- 迁移命名与执行规则见 [数据库迁移规范](../../references/migrations.md)。
- 仅对尚未建表的空库执行以下完整步骤。Compose 自动初始化成功后不要重复执行 003。对 Compose 内置 MySQL 手动执行迁移（容器内端口 3306，宿主机映射 3307）：

```bash
docker compose exec -T mysql mysql -uroot -proot gin_layout < migrations/001_create_user_order_tables.sql
docker compose exec -T mysql mysql -uroot -proot gin_layout < migrations/003_check_order_item_quantity.sql
docker compose exec -T mysql mysql -uroot -proot gin_layout < seeds/dev/002_seed_demo_user.sql
```

- 使用宿主机已有 MySQL 时，按 `infra.mysql.host/port` 配置连接（常见为 3306）：

```bash
mysql -h 127.0.0.1 -P 3306 -uroot -p -e 'CREATE DATABASE IF NOT EXISTS gin_layout CHARACTER SET utf8mb4'
mysql -h 127.0.0.1 -P 3306 -uroot -p gin_layout < migrations/001_create_user_order_tables.sql
mysql -h 127.0.0.1 -P 3306 -uroot -p gin_layout < migrations/003_check_order_item_quantity.sql
mysql -h 127.0.0.1 -P 3306 -uroot -p gin_layout < seeds/dev/002_seed_demo_user.sql
```

重置本地数据：

```bash
docker compose down -v
```

## 开发约定

- 接口方法在 `interface` 声明处写清业务语义、参数、返回值和错误。
- 实现项目内接口的方法使用 `// Method implements [Interface.Method].` 注释链接接口方法，例如 `// GetByID implements [UserStore.GetByID].`。
- 配置作为只读数据放入 `ServiceContext`；需要分组时按模块拆配置结构，不建汇总的 `BusinessConfig`，也不为配置字段定义接口。

## 验证

```bash
gofmt -l .
go build ./...
go test ./...
go vet ./...
make lint
```

## MySQL 集成测试

在模板根目录运行以下命令，将端口替换为专用 MySQL 8.4 测试实例的映射端口。测试使用 root，密码通过 `ORDER_TEST_MYSQL_PASSWORD` 传入，默认空密码。测试会创建独立的临时数据库，加载建表迁移，并在结束时删除该库。未设置 `ORDER_TEST_MYSQL_ADDR` 时跳过。

```bash
ORDER_TEST_MYSQL_PASSWORD=root ORDER_TEST_MYSQL_ADDR=127.0.0.1:3307 go test -race -count=1 -v ./internal/store ./internal/app ./cmd/api
```

每个场景独立建库。测试实例需开启 performance_schema。可用 `-run TestMySQLSchema`、`-run TestMySQLDevelopmentSeed` 或 `-run TestOrderQuantityRollback` 单独检查结构、开发数据和事务回滚。

`TestOrderConcurrentUserDelete` 通过 `performance_schema.data_lock_waits` 确认订单事务正在等待用户行锁。删除提交后返回用户不存在，删除回滚后同时写入订单和明细。`TestOrderLockWaitTimeout` 验证长短两种会话时限、MySQL 1205、连接复用与设置恢复。`TestMySQLMetadataLock` 验证两个用例的元数据锁时限。两类超时都检查等待清除、没有部分写入和释放锁后重试成功。

在支持 SIGTERM 的系统上，`TestAPIProcess` 在独立进程运行 API 入口，检查就绪、真实 gRPC 用户查询和在途 HTTP 订单。测试等待数据库用户行锁后发送 SIGTERM，确认 HTTP 停止监听，再释放锁并校验响应、落库结果和退出状态。

## 独立 gRPC 示例

运行 `go run ./cmd/grpc`，用上文 grpcurl 命令访问内存示例用户。默认地址为 `127.0.0.1:9090`，与双协议示例同时运行时通过 `GRPC_ADDR` 指定不同端口。

该入口与 `cmd/api` 共用 RPC 处理器和 `ProfileService`。通过 `user.Reader` 注入只读内存数据，不需要 Gin、数据库或缓存。执行 `go test -race ./cmd/grpc` 验证真实 TCP 调用、状态码、客户端取消传递到数据读取及服务停机。

## 数据库升级与时限

空库按 001、003 的顺序初始化，新增迁移直接放进 `migrations/`。002 的编号已保留。开发 seed 单独执行，不覆盖已有用户。

旧项目升级时保留项目原来的迁移目录和版本记录，只追加尚未应用的迁移。已登记 `002_seed_demo_user.sql` 的环境仍需按原文件名和校验和验证历史。若旧文件已丢失，可从[原始归档](migration-history/002_seed_demo_user.sql.original)恢复到旧项目的迁移目录，先核对迁移工具记录，再执行 003。归档的 SHA-256 为 `50836d0c03bbd7f5ea6d5b7e68f51c27e9d437feaea960ca9d6189caf5080f1e`。旧脚本会覆盖 ID 为 1 的用户名，禁止重放，也不要让未应用过 002 的环境执行它。不要用新版开发 seed 替换历史文件。

API 监听前检查表、必要字段及 MySQL 8.4 中 003 的数量约束。缺少约束、禁用约束或同名表达式不符都会阻止启动。应用账号需要能读取相关表的元数据。该检查不执行 DDL，完整迁移历史和其他结构差异由发布流程校验。`/readyz` 只探测关键依赖的连通性。

用户查询和下单各有 3 秒业务预算，保留更早的上游截止时间。API 池每条新连接默认将元数据锁单次等待限制为 2 秒，可通过 infra.mysql.params.lock_wait_timeout 显式调整。迁移使用独立连接。订单行锁上限另行管理，恢复会话配置使用额外的清理预算。
