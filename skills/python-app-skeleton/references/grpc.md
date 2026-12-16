# gRPC 用户查询

独立服务复制 [grpc 组件](../assets/extensions/grpc/)（含点文件），再把 [users.py](../assets/python-service/src/python_service/users.py) 放入 src/python_service/。该模块只依赖标准库。已有 HTTP 服务只合并 proto/、rpc.py、test_rpc.py 以及相关依赖、脚本和 codegen 组，复用现有 users.py，执行 uv lock。两种入口都使用同一 profile 用例。需要分开安装时见[多入口](workspace.md)。

## 生成与运行

从项目根执行。首轮生成完成后再构建，CI 从同一份协议和锁文件生成。将输出随 wheel 一起分发，使用者无需安装生成器。

```sh
uv lock # 仅首次生成，或在修改依赖后更新
uv lock --check
uv run --locked --group codegen python -m grpc_tools.protoc -I proto --python_out=src --pyi_out=src --grpc_python_out=src proto/python_service/user.proto
uv run --locked python -m unittest discover -s tests -p test_rpc.py -v
uv build
uv run --locked user-grpc --addr 127.0.0.1:19090
```

另一个终端用 `grpcurl -plaintext -import-path proto -proto python_service/user.proto -d '{"id":"1"}' 127.0.0.1:19090 user.v1.UserService/GetProfile` 查询 Alice。无需 grpcurl 时测试已通过真实临时端口调用。验证完成后 Ctrl+C 关闭。明文示例只用于本机。

## 修改契约

协议文件相对 proto 的路径决定 Python 导入路径，package 决定 RPC 全名。改名时同步目录、生成命令、入口和测试。保留字段编号，移除的编号用 reserved 保留。升级 grpcio-tools 时按生成文件的版本检查同步调整 grpcio、protobuf 最低版本，重新构建并在项目外安装测试。

访问拦截器只记录方法。客户端逐次设置 timeout，服务端查询最多 3 秒，保留上游取消。无效 ID、缺失用户、超时和连接失败分别映射 INVALID_ARGUMENT、NOT_FOUND、DEADLINE_EXCEEDED 和 UNAVAILABLE。SIGTERM 停机最多等待 5 秒。
