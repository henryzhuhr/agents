# 用户查询 API

Python 3.12+，使用内存数据。项目根执行以下命令。

```sh
uv lock # 仅首次生成，或在修改依赖后更新
uv sync --locked
uv run --locked python -m unittest discover -s tests -v
uv run --locked user-api --config configs/config.example.toml
```

另开终端执行 `curl -i -H 'X-Request-ID: demo' http://127.0.0.1:18080/api/v1/users/1`，预期返回 Alice 和同一请求 ID。访问 /docs 查看 OpenAPI。/livez 和 /healthz 检查存活，/startupz 和 /readyz 检查内存数据源已装配。Ctrl+C 停机。

默认读取当前目录下 configs/config.example.toml。安装 wheel 后自行提供配置文件，最少需要 [http] 表中的 host 字符串和 port 整数，USER_API_PORT 可覆盖端口。timeout 为查询超时秒数。log.level 支持 DEBUG、INFO、WARNING、ERROR，log.format 支持 json 或 text。解析失败或字段未知时退出。

通过 create_app(reader=...) 注入自定义异步读取器。注入者负责释放其资源。无效数字、非正 ID、缺失用户、超时分别返回 422、400、404、503。
