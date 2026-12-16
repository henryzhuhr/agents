---
name: python-app-skeleton
description: 用 Astral uv 规划、初始化、裁剪或审查 Python CLI、批处理、库、FastAPI、Worker 和 gRPC 项目骨架。支持按需接入 SQL、Redis、消息队列及 uv workspace。普通业务修改无需触发。
---

# Python 项目骨架

先确认交付物。规划或审查只给方案或发现。已有项目先读适用的 AGENTS.md、pyproject.toml、uv.lock 和相近入口，保留兼容的 Python 版本与工具，按[审查清单](references/review.md)逐步迁移。

## 按任务选择一个起点

新项目只复制所选模板的源码、测试、说明、项目配置和点文件，排除虚拟环境、缓存和构建产物。模板默认 Python 3.12、src 布局和 unittest。模板不带 `uv.lock`，新项目确定名称和依赖后先运行 `uv lock`，将锁文件随项目提交。

- 最小 CLI 直接使用 [python-app](assets/python-app/)，运行 `uv run --locked python-app Ada`。批量输入与退出码见[命令行](references/commands.md)。
- 供其他项目导入的纯库使用 [python-lib](assets/python-lib/)，按[库模式](references/library.md)验证公开 API。只打包 CLI 时继续用应用模板。
- 只需要轻量 HTTP 或需要完整用户查询服务时，按 [HTTP 选型](references/http.md) 选择最小实现或 [python-service](assets/python-service/)。
- 单次任务或定时 Worker 使用 [python-worker](assets/python-worker/)，执行、超时与退出见 [Worker](references/worker.md)。

改名时同步分发名、导入包、脚本、测试与 README，见[初始化和裁剪](references/scaffolding.md)。按需查阅[配置](references/config.md)、[日志](references/logging.md)和[编码规范](references/coding-standards.md)。

## 按需扩展

仅在任务明确需要时打开对应页并取用所选文件。独立 gRPC 可直接起步。已有项目先检查现有驱动、资源归属和启动方式。

- 持久化与迁移见 [SQLite / MySQL](references/database.md)，缓存见 [Redis](references/redis.md)。
- 消息按系统选择 [Kafka](references/kafka.md) 或 [RabbitMQ](references/rabbitmq.md)。
- 协议生成与服务见 [gRPC](references/grpc.md)，多入口、共享库和独立部署见 [uv workspace](references/workspace.md)。

## 依赖和验证

使用 `uv add 包名` 和 `uv add --dev 工具名`，提交 pyproject.toml 和 uv.lock。修改项目名或依赖后运行 `uv lock`。已有锁文件直接校验，避免手工修改环境或维护重复的 requirements.txt。

在项目根运行 `uv lock --check`、`uv sync --locked`、`uv run --locked python -m unittest discover -s tests -v`，再执行真实入口。分发时用 `uv build` 和干净环境验证 wheel。按[测试指南](references/testing.md)检查实际依赖，报告执行结果与未验证范围。维护 Skill 时按[场景验收](references/acceptance.md)复核。
