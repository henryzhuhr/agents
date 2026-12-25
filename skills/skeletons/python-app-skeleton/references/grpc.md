# gRPC 用户查询

独立应用使用不同于 HTTP 服务的分发名和导入包，例如 `user-rpc` 和 `user_rpc`。同包双入口复用已有 users.py 和脚本表。示例的 asyncio.timeout 需要 Python 3.11 或相应兼容实现。

1. 从 [gRPC 示例](../assets/extensions/grpc/)取 rpc.py 和 [users.py](../assets/extensions/service/users.py) 放入 src/user_rpc/，test_rpc.py 放入 tests/，user.proto 放入 proto/user_rpc/。替换为实际包名，协议目录、测试导入、脚本和生成命令同步调整。保留协议中的 RPC 全名与字段编号。
2. 在 project.scripts 登记 `user-grpc = "user_rpc.rpc:main"`。独立项目去掉占位命令，不带 HTTP 依赖。按目标环境确认生成器与运行库版本匹配，升级后核对生成代码中的运行时最低版本。

```sh
uv add grpcio protobuf
uv add --group codegen grpcio-tools
uv run --locked --group codegen python -m grpc_tools.protoc -I proto --python_out=src --pyi_out=src --grpc_python_out=src proto/user_rpc/user.proto
uv run --locked python -m unittest discover -s tests -p test_rpc.py -v
uv build
uv run --locked user-grpc --addr 127.0.0.1:19090
```

首次构建和 CI 先生成协议，确认 wheel 含生成模块且无需 grpcio-tools。测试通过临时端口调用真实 RPC，另可用 grpcurl 导入同一协议查询 user.v1.UserService/GetProfile。验证后关闭服务。明文示例只用于本机。各自部署时按 [workspace](workspace.md) 分包。
