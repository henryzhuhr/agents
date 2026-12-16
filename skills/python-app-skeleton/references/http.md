# HTTP 服务与双入口

选取 [web.py](../assets/python-app/src/python_app/web.py) 和 [test_web.py](../assets/python-app/tests/test_web.py)。示例命令使用模板包名，重命名后同步替换。

- **仅 HTTP** 省去 CLI 源码、测试和 `[project.scripts]`。把 `http` 中的依赖移到 `[project].dependencies`，删除可选依赖表。按常规方式锁定、同步和测试，启动命令去掉 `--extra http`。
- **双入口** 保留两个入口及各自测试。CLI 不导入 Web 模块，包初始化时也不加载框架。共用业务逻辑放在独立模块。先在默认环境运行 CLI 测试和实际命令，再启用 HTTP。安装 wheel 时使用 `包名[http]` 启用服务。

[模板 README](../assets/python-app/README.md) 给出两种环境的完整命令。普通 `uv run` 可能移除未选择的可选依赖，双入口运行服务和全量测试时都要带 `--extra http`。

用回环地址验证实际响应，端口冲突时同步调整启动参数和请求地址。等待服务就绪，确认健康检查返回 HTTP 200 和预期 JSON，最后关闭服务。没有明确需求时不添加数据库、鉴权或部署配置。
