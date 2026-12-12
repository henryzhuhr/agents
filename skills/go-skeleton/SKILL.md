---
name: go-skeleton
description: 规划、创建和审查 Go 项目骨架。用于初始化 CLI、批处理、Worker、RESTful API、其他 HTTP 或 gRPC 服务，组织多二进制与单仓库多服务，划分模块职责或渐进重构目录。也适用于 Gin 服务的 pytest 端到端测试布局。普通业务逻辑修改无需触发。
---

# Go 项目骨架

新项目采用以下默认约定。已有项目优先遵循用户要求、仓库指令和现行架构，保留原有技术栈、接口行为与测试方式。

## 选择任务

涉及具体仓库时，先查看目标目录和适用的 `AGENTS.md`。已有项目按需查看 `go.mod`、进程入口和相近模块，沿调用链确认职责。

| 用户任务 | 从哪里开始 | 交付范围 |
| --- | --- | --- |
| CLI、批处理、Worker 或多个可执行程序 | [可执行程序](references/commands.md) | 按进程划分入口，按需共享业务包 |
| 新建或审查 RESTful API | [资源与 HTTP 契约](references/rest.md) | 按资源设计路由、状态码和测试，沿用指定的 HTTP 框架 |
| 纯 gRPC 服务 | [gRPC 接入](references/grpc.md) | 注册契约与拦截器，不引入 HTTP 框架 |
| 同仓库多个独立服务 | [多服务布局](references/monorepo.md) | 根目录 `cmd/<服务>` 各自启动，`app/<服务>/internal` 隔离业务实现，共用基础库 |
| 拆分服务、跨服务访问数据 | [数据所有权与依赖方向](references/service-boundaries.md) | 确定数据所有者、一致性要求和失败处理 |
| 规划 HTTP 服务目录 | [顶层目录](references/layout.md#顶层目录) | 给出适合当前规模的目录树、职责和依赖方向。只要求设计时不写代码 |
| 新建 Gin 服务或复用模板 | [初始化与裁剪](references/scaffolding.md) | 按所需协议和依赖生成可运行项目，移除无关示例 |
| 新增业务模块 | [模块边界](references/modules.md) | 沿用现有模块的装配方式，连接实际入口、业务用例和必要的存储操作 |
| 调整已有结构 | [渐进迁移](references/modules.md#已有项目迁移) | 先列出现有路径、目标路径和原因，再按模块迁移 |
| 审查分层或模板 | [审查清单](references/review.md) | 给出问题、证据和建议。仅要求审查时不改文件 |

只要求设计或审查时不改文件。先按进程选择布局，再查实际使用的协议。信息足够时直接完成任务，无需通读 references。遇到具体问题再查[专题索引](#按需查阅)，需要可运行示例时只打开相关模板文件。

## 核心约定

- 每个可执行程序独立管理配置、取消、资源和退出。入口处理协议或参数，业务逻辑保留在可测试的包内。仅在需要时引入持久化和服务分层。
- 单服务装配遵循所选协议。多服务以多服务布局为准，根目录入口只调用应用公开的启动函数，配置和资源在应用内装配。
- 新建 Gin 服务默认包含公共日志库 `pkg/logger`（slog + zap）和 RequestID、AccessLog、Recovery。最小 Gin 服务也保留这四项，用户明确要求调整时按其要求处理。接入方式见[新项目日志基线](references/scaffolding.md#新项目日志基线)。
- 只创建实际使用的目录和依赖。保留项目现有的响应格式、配置来源和部署方式，避免为套用示例引入额外组件。

## 按需查阅

| 当前要决定的事 | 参考资料 |
| --- | --- |
| 进程启动、请求级 Service、配置注入 | [应用装配](references/assembly.md) · [配置与依赖注入](references/assembly.md#配置与依赖注入) |
| Gin 路由、Handler 和中间件放在哪里 | [HTTP 接入](references/http.md) |
| GORM 映射、仓储接口、跨表事务 | [Store 规范](references/store.md) |
| SQL 版本、示例数据和上线顺序 | [数据库迁移](references/migrations.md) |
| gRPC 契约、拦截器、复用 HTTP 业务用例 | [gRPC 接入](references/grpc.md) |
| 资源初始化、数据库连接、缓存或限流 | [生命周期](references/infrastructure.md) · [MySQL](references/mysql.md) · [Redis](references/redis.md) |
| 消息发布、消费与重试 | [消息代码归属](references/messaging.md) · [Kafka](references/kafka.md) · [RabbitMQ 连接](references/rabbitmq.md) · [发布确认](references/rabbitmq-publish.md) |
| 日志引擎、Gin 接入或错误日志 | [日志级别](references/logging.md) · [slog 与 zap](references/logger.md) · [Gin](references/gin-logging.md) · [请求关联](references/gin-logging.md#请求关联) · [记录时机](references/http-errors.md) |
| 接口注释、import 分组和 lint 配置 | [Go 编码约定](references/coding-standards.md) |
| 组织真实 HTTP 接口测试 | [pytest 端到端测试](references/testing.md) |
| 需要对照可运行实现 | [示例代码索引](references/examples.md)，只查看涉及的源文件 |

## 验证与交付

验证多个程序或检查意外依赖时使用[场景验收与入口检查](references/acceptance.md)。

代码变更后检查模块路径、入口、依赖装配和错误处理。对改动文件执行 `gofmt`，运行相关测试、`go build ./...` 和项目规定的检查。Gin 模板的完整验收见[初始化与裁剪](references/scaffolding.md#验收)。

交付时说明实际完成的范围、验证结果及未验证项。没有启动真实依赖时，明确区分单元测试和集成验证。
