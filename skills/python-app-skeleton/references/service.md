# 带配置和探针的用户服务

仅需健康检查时使用[轻量 HTTP](http.md)。以下示例使用 Python 3.11 起提供的 tomllib 和 asyncio.timeout。更早的目标版本需选择兼容的 TOML 解析器和超时实现。

1. 从[用户服务示例](../assets/extensions/service/)将 app.py、config.py、logs.py、main.py、users.py 放入实际包，复制 tests/ 下的测试并替换其中的 `python_service`。将 config.example.toml 放到项目根的 configs/。保留生成的构建配置，移除占位命令。
2. 运行 `uv add 'fastapi>=0.115,<1' 'pydantic>=2,<3' 'starlette>=0.40' 'uvicorn>=0.32,<1'` 和 `uv add --dev 'httpx>=0.27,<1'`。在 project.scripts 登记 `user-api = "python_service.main:main"`，替换包名。
3. 锁定、同步、测试后运行 `uv run --locked user-api --config configs/config.example.toml`。安装 wheel 后单独提供配置。默认监听 127.0.0.1:18080，环境变量 USER_API_PORT 可换端口。按需查看[配置](config.md)和[日志](logging.md)。

请求 /api/v1/users/1 核对 Alice 和 X-Request-ID 回传，非正 ID、缺失用户、非法格式分别返回 400、404、422。查询超时或连接失败返回 503。检查 /livez、/healthz、/startupz、/readyz 后关闭服务。

默认使用内存。接入[数据库](database.md)时在 lifespan 中管理资源，外部注入的 Reader 由调用者释放。就绪探针限时检查关键依赖，存活探针保持独立。
