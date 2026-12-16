---
name: python-app-skeleton
description: 规划、初始化、裁剪或审查使用 Astral uv 管理的 Python 项目骨架，适用于 CLI、批处理、轻量 HTTP 服务和可分发的库的目录、依赖、入口、锁文件及测试。普通业务逻辑修改无需触发。
---

# Python 项目骨架

先确认交付物和入口。规划或审查只给方案或发现；修改已有项目时先读适用的仓库约束、`pyproject.toml`、`uv.lock` 和现有入口，保留兼容的 Python 版本、命名与测试工具。

## 选择入口

新项目从[同一份项目模板](assets/python-app/)选取文件，保留点文件、`pyproject.toml`、README 和 `src/python_app/__init__.py`。默认使用 Python 3.12。不要整目录覆盖已有项目。

- CLI 或批处理只取 [cli.py](assets/python-app/src/python_app/cli.py) 和 [test_cli.py](assets/python-app/tests/test_cli.py)，保留 `[project.scripts]`，去掉 `[project.optional-dependencies]`。无需第三方运行依赖。
- HTTP 服务或 CLI 与 HTTP 并存时，按[服务入口](references/http.md)选择文件、依赖和验证命令。
- 仅需可导入的 API 时按[纯库](references/library.md)裁剪。只打包 CLI 时保留命令入口。

同步更新分发名、描述、包目录、脚本映射、测试导入和 README，只保留实际交付的用法。例如分发名 `my-tool` 对应包名 `my_tool`。

## 用 uv 管理依赖

- 运行依赖用 `uv add <包名>`，开发工具用 `uv add --dev <包名>`。不维护第二套 `requirements.txt`，不用 `pip install` 改项目环境。
- 模板不带 `uv.lock`：确定生成项目的名称和依赖后，首次运行 `uv lock`。应用和库都提交 `pyproject.toml` 与 `uv.lock`，用于复现开发与 CI 环境；不提交 `.venv/`。已有锁文件时先运行 `uv sync --locked`，不要为启动示例顺手更新依赖。
- 新项目可以用 `uv init --package --build-backend uv` 创建可安装的 `src/` 布局。用模板时不再运行 `uv init`。

## 验证

从生成项目根目录运行 `uv lock --check`、`uv sync --locked`、`uv run --locked python -m unittest discover -s tests -v`，再执行实际入口。含可选 HTTP 依赖时使用服务页的同步和测试命令。要分发的项目运行 `uv build`，并在干净环境里验证安装后的入口或公开 API。交付时说明实际执行的检查与未验证的范围。
