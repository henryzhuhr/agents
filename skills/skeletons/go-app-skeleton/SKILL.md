---
name: go-app-skeleton
description: 规划、初始化、裁剪或审查 Go 项目骨架。适用于 CLI、Worker、RESTful API、Gin、gRPC、Go 代码生成选型、多二进制和单仓库多服务的目录、依赖与启动方式，也适用于渐进迁移和 HTTP 端到端测试布局。普通业务逻辑修改无需触发。
---

# Go 项目骨架

先确认交付物和进程类型。规划或审查只给出方案或发现。涉及已有仓库时先看适用的 `AGENTS.md`、`go.mod`、入口和相近模块，保留项目约定与接口行为。

## 选择起点

按当前任务只打开对应的一页。需要下一个决策时再沿页内链接查阅。需要可运行实现时再看[示例索引](references/examples.md)中的相关文件。

| 任务 | 起点 |
| --- | --- |
| CLI、批处理、Worker、同一应用的多个进程 | [可执行程序](references/commands.md) |
| RESTful API、HTTP 接口或目录规划 | [REST 契约](references/rest.md) 或 [HTTP 布局](references/layout.md) |
| 新建 Gin 服务、裁剪现有模板 | [初始化与裁剪](references/scaffolding.md) |
| 独立 gRPC 或 HTTP 与 gRPC 共用业务 | [gRPC](references/grpc.md) |
| 使用 `go:generate` 或裁剪生成工具 | [gRPC 协议生成](references/code-generation.md) 或 [其他场景选型](references/generator-options.md) |
| 同仓库独立服务、拆分数据所有权 | [多服务布局](references/monorepo.md) 或 [服务边界](references/service-boundaries.md) |
| 新增模块、调整已有分层 | [模块边界与迁移](references/modules.md) |
| 审查项目、组织 pytest 接口测试 | [审查清单](references/review.md) 或 [端到端测试](references/testing.md) |

## 生成原则

- 模板保留 `go.mod`，不携带 `go.sum`；确定实际模块与依赖后，在每个保留的模块运行 `go mod tidy`，并在独立项目提交生成的校验文件。
- 只生成用户需要的入口和依赖。新建 Gin 服务默认保留 `pkg/logger`、RequestID、AccessLog 和 Recovery。其他进程无需为复用日志引入 Gin。
- 需要业务示例时只演示按 ID 查询用户，默认使用内存。已有实际用例时用它替代示例。空骨架不生成业务表或占位模块。
- 配置文件由入口通过命令行参数指定，保留默认路径。单项参数可按需支持环境变量。详见[启动参数与应用装配](references/assembly.md#启动参数)。
- 按需查阅[公共日志](references/logging.md)、[外部依赖](references/infrastructure.md)或[编码约定](references/coding-standards.md)。未要求的协议、客户端和示例不带入交付项目。

## 验证

执行适用的格式检查、构建和测试，验证实际入口。多程序或依赖隔离见[场景验收](references/acceptance.md)。说明保留的功能、验证结果和没有运行的场景，区分单元测试与真实外部依赖验证。
