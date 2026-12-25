# 多入口与 workspace

同一发布单元用 project.scripts 登记多个入口。部分入口需要的依赖用可选组隔离，参见[双入口](http.md)。独立部署且版本范围兼容时可用 workspace。依赖无法共同解析时改用独立项目与锁文件。

## HTTP 和 Worker 共享业务

仅在明确要共享工作区时执行。已有仓库核对成员范围，保留原配置和成员。新建工作区在空根目录的 pyproject.toml 写入以下配置。

```toml
[tool.uv.workspace]
members = ["apps/*", "packages/*"]
```

从根目录按需执行以下命令，按目标版本加 --python，不使用 --no-workspace。检查成员匹配范围，提交一个根 uv.lock，忽略 .venv/ 和构建产物。

```sh
uv init --package --build-backend uv --name user-api apps/api
uv init --package --build-backend uv --name user-worker apps/worker
uv init --lib --build-backend uv packages/user-core
```

- 将 [users.py](../assets/extensions/service/users.py) 放入 packages/user-core/src/user_core/，移除占位函数并为共享用例写测试。库不引入服务器或客户端。
- 在两个应用的 project.dependencies 中加入 `"user-core"`，在各自的 `[tool.uv.sources]` 中加 `user-core = { workspace = true }`。依赖来自工作区，发布时另行提供库的 wheel。
- 按[用户服务](service.md)装配 API，从 user_core.users 导入类型和用例，无需重复复制 users.py。按 [Worker](worker.md) 装配任务，在 run_task 中调用 `await profile(MemoryReader(), 1)` 并输出用户名称。各自管理资源。

## 验证

在根运行 `uv lock`、`uv lock --check`、`uv sync --locked --all-packages`。从根按成员执行 `uv run --locked --package user-worker python -m unittest discover -s apps/worker/tests -v`，其余成员替换包名和路径。检查各自入口。

```sh
uv run --locked --package user-worker worker --once
uv run --locked --package user-api user-api --config apps/api/configs/config.example.toml
```

验证 HTTP 后停止服务。用 `uv build --all-packages` 输出到空目录。为每个应用单独创建干净环境，安装该应用和 user-core 两个 wheel，再从项目外运行入口。确认 API 未带 Worker，Worker 未带 FastAPI，两个入口都返回 Alice。
