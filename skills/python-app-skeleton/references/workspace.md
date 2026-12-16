# 多入口与 uv workspace

一个交付包、相同依赖和发布周期时，直接在 pyproject.toml 的 project.scripts 逐个登记入口。把各自的启动逻辑放在独立模块，避免 __init__.py 导入服务器或初始化资源。若只部分入口需要额外依赖，放入 project.optional-dependencies，并用 `uv sync --locked --extra http` 等分别验证。需要独立安装、构建或部署时，每个交付物单独成包。

## API 和 Worker 共享用户用例

新建空目录并在根写入 pyproject.toml。已有仓库先核对成员范围与锁文件。所有成员需有兼容的 Python 和依赖版本。依赖无法一起解析时拆成独立项目和锁文件。

```toml
[tool.uv.workspace]
members = ["apps/*", "packages/*"]
```

按需选择成员。以下演示两个入口与一个共享库。只复制源码、项目文件、点文件、文档和测试，移除成员自己的 uv.lock、虚拟环境与构建缓存。根目录用 .python-version 选择 3.12，在根 .gitignore 忽略 .venv/、dist/、__pycache__/，提交一个根 uv.lock。

1. 将 [HTTP 模板](../assets/python-service/) 放到 apps/api，[Worker 模板](../assets/python-worker/) 放到 apps/worker。保留分发名 python-service 和 python-worker。
2. 基于[纯库模板](../assets/python-lib/) 建立 packages/user-core。分发名改为 user-core，导入名 user_core。把 API 的 users.py 移到 src/user_core/users.py，移除库的问候示例并更新测试、README。库只暴露业务类型与用例。API 的 app.py 改为从 user_core.users 导入。
3. 在两个应用的 pyproject.toml 中分别将 "user-core" 追加到 project.dependencies，并在文件末尾追加以下表。发布后的包按分发名解析，内部共享库应随应用一起提供。

```toml
[tool.uv.sources]
user-core = { workspace = true }
```

Worker 的 main.py 导入 `from user_core.users import MemoryReader, profile`，将 run_task 改为以下实现。按业务调整测试与文档。

```python
async def run_task() -> None:
    user = await profile(MemoryReader(), 1)
    print(user.name, flush=True)
```

各服务拥有自己的配置、连接与数据访问权限。共享代码不会跨进程共享内存或连接池。独立服务拥有的数据通过契约访问，跨服务调用设置期限和失败策略。

## 验证

从根目录执行，API 的配置路径按当前工作目录解析。启动后核对 /readyz 和 /api/v1/users/1，结束时释放端口。

```sh
uv lock
uv lock --check
uv sync --locked --all-packages
uv run --locked --package python-worker worker --once
uv run --locked --package python-service user-api --config apps/api/configs/config.example.toml
```

在项目根按成员执行 `uv run --locked --package python-worker python -m unittest discover -s apps/worker/tests`，其余成员替换包名与路径。共享环境可能掩盖漏声明的依赖。另用新目录对每个入口做独立 wheel 验证。

```sh
check=$(mktemp -d)
uv build --all-packages --out-dir "$check/dist"
uv venv "$check/worker"
uv venv "$check/api"
uv pip install --python "$check/worker/bin/python" "$check"/dist/user_core-*.whl "$check"/dist/python_worker-*.whl
uv pip install --python "$check/api/bin/python" "$check"/dist/user_core-*.whl "$check"/dist/python_service-*.whl
"$check/worker/bin/worker" --once
"$check/worker/bin/python" -I -c 'from importlib.util import find_spec; assert find_spec("fastapi") is None'
"$check/api/bin/python" -I -c 'from importlib.util import find_spec; assert find_spec("python_worker") is None'
"$check/api/bin/user-api" --config apps/api/configs/config.example.toml
```

预期 Worker 输出 Alice，API 返回同名用户。只有目标应用的命令和所需依赖进入各自的环境。
