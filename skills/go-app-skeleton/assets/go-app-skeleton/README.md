# Go 服务骨架

示例只有一个业务用例，按 ID 查询用户。默认启动 Gin 和只读内存数据，无需 Docker。可选 MySQL、Redis、Kafka、RabbitMQ 和 gRPC。

## 快速运行

在本目录使用 Go 1.25 或更高版本，并遵守所选依赖的最低 Go 版本。模板不附带 `go.sum`；确定模块名及依赖后，先运行 `go mod tidy`。独立项目应提交 `go.mod` 及生成的 `go.sum`（无外部依赖时可能不生成）。

```sh
go run ./cmd/api -config configs/config.example.yaml
```

另开终端验证。

```sh
curl -i http://127.0.0.1:8080/readyz
curl -i -H 'X-Request-ID: demo' http://127.0.0.1:8080/api/v1/users/1
```

用户 1 返回 `{"id":1,"name":"Alice"}`。无效 ID 返回 400，未找到返回 404，内部错误返回通用 500。用响应头 `X-Request-ID` 关联日志。

- [入口](cmd/api/main.go)加载配置、创建日志器并监听退出信号。[应用](internal/app/api.go)负责启动和关闭服务。
- [HTTP 路由](internal/server/http/router/api.go)注册 RequestID、AccessLog、Recovery。[用户处理器](internal/server/http/handler/user/profile.go)解析参数并映射业务错误。
- [查询用例](internal/service/user/profile.go)只依赖 `user.Reader`，使用 3 秒期限并保留上游更短的期限。[资源装配](internal/app/resources.go)选择[内存](internal/store/memory/user.go)或 [MySQL](internal/store/user.go)。
- 业务使用 `log/slog`，默认输出 JSON 到 stderr。等级支持 debug、info、warn、error。接入方法见[公共日志库](pkg/logger/README.md)。

## 启动配置

API 默认读取 `configs/config.yaml`。首次使用默认路径时，把[示例](configs/config.example.yaml)复制到该位置，再执行 `go run ./cmd/api`。需要切换文件时使用 `-config`，原有启动脚本中的 `CONFIG_FILE` 已不生效。相对路径按进程工作目录解析。

编译后的程序使用相同参数。用 `-h` 查看帮助，无需准备配置文件。

```sh
go build -o bin/api ./cmd/api
./bin/api -config configs/config.example.yaml
```

一次只加载一个文件中的一份 YAML 文档。文件缺失、字段未知或配置无效时，启动失败，不回退到其他文件。

## 选择组件

在自己的配置文件中取消所需配置段及其父级的注释，再启动 API。

### MySQL

```sh
docker compose up -d --wait mysql
```

启用 `infra.mysql` 后，HTTP 和同进程 gRPC 都从 MySQL 查询，不回退到内存。启动仅检查连接。空库要先执行[用户表迁移](migrations/001_create_user.sql)才能查询。全新 Compose 数据目录自动按序执行 `migrations/*.sql`，再加载[本地数据](seeds/dev/001_seed_demo_user.sql)。保留 [init-mysql.sh](scripts/init-mysql.sh) 的非可执行权限。已有数据库由部署流程管理迁移，不覆盖已应用的版本，不自动删除旧表。

连接池默认最多打开 20 条连接、空闲 5 条，连接生命周期 3 分钟。启动 Ping、拨号默认各 3 秒，驱动单次读写默认各 5 秒。可在 `infra.mysql.params` 指定 `timeout`、`readTimeout`、`writeTimeout`，例如 `readTimeout: 8s`。API 连接默认 `lock_wait_timeout: "2"`，显式设置优先。生产凭据由部署环境提供。

### 其他依赖

| 选择 | 启动本地实例 | 作用 |
| --- | --- | --- |
| `infra.redis` | `docker compose --profile redis up -d --wait redis` | 单节点、本地端口 16379，也支持 Cluster、Sentinel |
| `infra.kafka` | `docker compose --profile kafka up -d --wait kafka` | Broker 探测，本地端口 19092 |
| `infra.rabbitmq` | `docker compose --profile rabbitmq up -d --wait rabbitmq` | 建连与断线重连，本地端口 5673 |

未配置或设为 null 时不连接。已配置的资源必须启动成功，参与就绪检查并按登记逆序关闭。客户端供实际业务按需注入，用户查询不读写缓存或消息。启动可选服务时指定服务名，避免同时启动不需要的 MySQL。

单机 Redis 的 URL 中，`max_retries=-1` 禁用重试，更小的值会被拒绝。读写超时建议用正时长，如 `read_timeout=1s`。无单位的 `-1` 仍遵守请求期限，`-1s` 等会绕过期限的值无法通过启动校验。连接池大小和连接数必须在非负 int32 范围内。

`/livez`、`/healthz`、`/startupz` 只报告进程存活。`/readyz` 在 2 秒总预算内检查关键依赖，成功返回 200，失败返回 503。它不校验业务表。API 停机时 HTTP 和 gRPC 共享 15 秒排空窗口。

### Redis Cluster

使用已有集群时，用下面的配置替换单机 Redis 的 `url`。本地 Compose 只提供单机 Redis。应用需要能访问集群公布的节点地址。

```yaml
infra:
  redis:
    mode: cluster
    addrs: ["127.0.0.1:7000", "127.0.0.1:7001", "127.0.0.1:7002"]
    cluster_state_reload_interval: 5s
```

拓扑刷新间隔省略或设为 `0s` 时默认使用 `1s`。仅 Cluster 可配置正时长，负值会导致启动失败。访问过期槽位映射时，go-redis 异步刷新拓扑。缩短间隔有助于更快发现新主节点，也会增加拓扑查询。实际恢复时间还取决于选主、拨号和重试。

可用 `REDIS_TEST_CLUSTER_ADDR=127.0.0.1:7000 go test -count=1 -run TestAPIClusterReloadInterval ./internal/app` 在无需认证的测试集群上核对驱动参数。未指定地址时只验证本地配置。

### gRPC 用户查询

在 API 进程中提供同一用例时，监听地址只由 YAML 的 `grpc.addr` 指定。

只需要 gRPC 时执行 `go run ./cmd/grpc`，使用内存用户，无需配置文件或外部服务。独立入口优先使用 `-addr`，其次读取非空的 `GRPC_ADDR`，默认监听 `127.0.0.1:9090`。例如，可用 `go run ./cmd/grpc -addr 127.0.0.1:9091` 切换端口。

两种方式均为本地明文示例，建连握手上限 2 秒，独立进程停机窗口 5 秒。以下请求使用默认地址。

```sh
grpcurl -plaintext -import-path . -proto pkg/grpc/user/v1/user.proto \
  -d '{"id":"1"}' 127.0.0.1:9090 user.v1.UserService/GetProfile
```

RPC 的 ID 为 0 时返回 InvalidArgument，用户不存在返回 NotFound。修改[契约](pkg/grpc/user/v1/user.proto)或模块名时更新 `go_package` 并重新生成。生成文件已提交，构建和测试无需安装 protoc。

### 重新生成协议

在模块根目录执行以下命令。生成需要 POSIX sh、find 和 protoc 31.1（可通过 `PROTOC` 指定可执行文件路径）。[独立工具模块](pkg/grpc/tools/go.mod) 固定两个 Go 插件的版本，首次运行需要下载依赖，无需全局安装插件。

```sh
GOWORK=off go -C pkg/grpc/tools mod tidy  # 独立插件模块首次初始化
go generate ./...  # 或 make generate。只生成协议可用 make proto
go test ./...
git status --short -- pkg/grpc
```

[生成入口](pkg/grpc/generate.go) 默认扫描 `pkg/grpc` 下的全部协议，源文件路径相对模块根目录。提交契约和对应生成文件。核对已提交结果时，重新生成后该目录应无变化。

## 验证

```sh
go build ./...
go test -race ./...
go vet ./...
make lint
```

`make lint` 和 `make fmt` 使用 golangci-lint v2。未设置 `MYSQL_TEST_ADDR` 时跳过真实 MySQL 测试。下列命令只对专用测试实例执行，使用 root 创建和清理独立临时库。

```sh
MYSQL_TEST_ADDR=127.0.0.1:3307 MYSQL_TEST_PASSWORD=root go test -race -count=1 -v ./internal/app
```
