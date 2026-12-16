---
name: python-app-skeleton
description: 规划、初始化或审查使用 Astral uv 管理的 Python 项目骨架，适用于 CLI、批处理和轻量 HTTP 服务的目录、依赖、入口、锁文件及测试。普通业务逻辑修改无需触发。
---

# Python 项目骨架

先确认交付物和入口。规划或审查只给方案或发现；修改已有项目时先读适用的仓库约束、`pyproject.toml`、`uv.lock` 和现有入口，保留兼容的 Python 版本、命名与测试工具。

## 最短路径

- 新建 CLI 或批处理，复制 [可运行的最小模板](assets/python-app/) 的内容，包括点文件。模板默认 Python 3.12、`src/` 布局、标准库 CLI 和测试，无第三方运行时依赖。
- 按需求重命名时，同步更新 `[project].name`、`[project.scripts]`、`src/` 包目录、测试导入和 README 命令。改动项目名或依赖后运行 `uv lock`，再验证锁文件。不要向已有仓库整目录覆盖。
- 需要 Web API 时再读 [轻量 HTTP 服务](references/http.md)。没有 Web 需求就不加框架、数据库或后台进程。

## 用 uv 管理依赖

- 运行依赖用 `uv add <包名>`，开发工具用 `uv add --dev <包名>`。不维护第二套 `requirements.txt`，不用 `pip install` 改项目环境。
- 应用提交 `pyproject.toml` 与 `uv.lock`，不提交 `.venv/`。已有锁文件时先运行 `uv sync --locked`，不要为启动示例顺手更新依赖。
- 新项目可以用 `uv init --package --build-backend uv` 创建可安装的 `src/` 布局。用模板时不再运行 `uv init`。

## 验证

从生成项目根目录运行 `uv lock --check`、`uv sync --locked`、`uv run --locked python -m unittest discover -s tests -v`，再执行实际入口。Web 服务验证 HTTP 响应并在测试后关闭进程。需要分发包时运行 `uv build`。交付时说明实际执行的检查与未验证的范围。
