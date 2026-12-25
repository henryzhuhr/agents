---
name: python-app-skeleton
description: 规划、初始化、裁剪或审查使用 Astral uv 管理的 Python 项目骨架，适用于 CLI、批处理、HTTP、Worker、gRPC、纯库和 uv workspace，可按需接入 SQL、Redis 或消息队列。普通业务逻辑修改无需触发。
---

# Python 项目骨架

先确认交付物和入口。规划或审查只给方案或发现；修改已有项目时先读适用的仓库约束、`pyproject.toml`、`uv.lock` 和现有入口，保留兼容的 Python 版本、命名与测试工具。

## 初始化新项目

先检查用户要求、仓库约定、部署环境和父目录的 `pyproject.toml`。已有项目跳过初始化，沿用现有配置和测试流程。

有明确版本目标时给初始化命令加 `--python <版本>`，否则优先沿用 uv 的选择。

1. 独立应用在父目录运行 `uv init --no-workspace --package --build-backend uv <项目目录>`，纯库将 `--package` 换成 `--lib`。空目录内可用 `.`。仅在明确需要加入父级 uv workspace 时省略 `--no-workspace`，核对成员列表和共享锁文件。若父级成员通配符已覆盖独立项目路径，先解决路径冲突，不能仅靠初始化参数隔离后续操作。
2. 进入项目，核对 `pyproject.toml`、包目录和 `.python-version`（如有）。区分开发解释器和 `requires-python` 支持范围，检查构建后端、依赖和示例语法与目标环境的兼容性。按需调整实现或配置，不能擅自提高最低版本。
3. 以[项目模板](assets/python-app/)为目标结构，按入口选取源码和测试。使用生成的包名替换 `python_app`，清理 uv 的占位实现，核对描述、作者和 README。按需合并忽略规则，确保源码和锁文件可提交。

## 选择入口

- 最小 CLI 选 [cli.py](assets/python-app/src/python_app/cli.py) 和 [test_cli.py](assets/python-app/tests/test_cli.py)。将 `[project.scripts]` 的命令指向实际包的 `cli:main`，例如 `my-tool = "my_tool.cli:main"`。无需第三方运行依赖。需要文件或管道输入时看[批处理](references/commands.md)。
- 轻量 HTTP 或双入口按[服务入口](references/http.md)接入。双入口同时执行上面的 CLI 步骤。需要分层配置、结构化日志、异常处理和探针时改用[进阶 HTTP 服务](references/service.md)。
- 单次任务或周期执行见 [Worker](references/worker.md)，协议生成和 RPC 见 [gRPC](references/grpc.md)，多包协作和独立部署见 [workspace](references/workspace.md)。
- 仅需可导入的 API 时按[纯库](references/library.md)实现。只打包 CLI 时保留命令入口。

## 按需扩展

只取用需要的实现和测试，保持包初始化无副作用。未要求基础设施时不引入客户端、迁移工具或容器配置。

- 按需接入 [SQLite 或 MySQL](references/database.md)、[Redis](references/redis.md)、[Kafka](references/kafka.md) 或 [RabbitMQ](references/rabbitmq.md)。
- 单独处理[配置](references/config.md)、[日志](references/logging.md)、[编码规范](references/coding-standards.md)或[项目审查](references/review.md)时直接进入对应页。

## 用 uv 管理依赖

- 运行依赖用 `uv add <包名>`，开发工具用 `uv add --dev <包名>`。不维护第二套 `requirements.txt`，不用 `pip install` 改项目环境。
- 确定项目名称和依赖后运行 `uv lock`。应用和库都提交 `pyproject.toml` 与 `uv.lock`，用于复现开发与 CI 环境；不提交 `.venv/`。已有锁文件时先运行 `uv sync --locked`，不要为启动示例顺手更新依赖。

## 验证

在项目根目录运行 `uv lock --check`、`uv sync --locked`，用 `uv run --locked python -V` 核对实际解释器。虚拟 workspace 根使用共享锁并执行 `uv sync --locked --all-packages`（或 `--package <成员>`），按成员运行其测试和入口。

- 新项目默认运行 `uv run --locked python -m unittest discover -s tests -v`。可选 HTTP 依赖按服务页分别验证基础和完整环境。
- 已有项目先从 README、任务脚本或 CI 确认测试命令、执行目录和配置，按原命令运行。沿用该项目的测试工具编写新增测试。
- 核对实际执行的用例和结果。零用例、目标测试未收集或全部跳过都不能算通过，排查发现路径、依赖和运行环境后复测。

运行实际入口。要分发的项目运行 `uv build`，并在干净环境里验证安装后的入口或公开 API。交付时说明实际执行的检查与未验证的范围。
