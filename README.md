# Agents

## 快速开始

查看此仓库中所有可用的技能

```bash
npx skills add henryzhuhr/agents --list
```

## 技能列表

### 项目骨架（skeletons）

#### go-app-skeleton

[go-app-skeleton](./skills/skeletons/go-app-skeleton/SKILL.md) 用于规划、创建和审查 Go 项目骨架，覆盖命令行工具、Worker、RESTful API、其他 HTTP 服务、gRPC 和单仓库多服务。附带可运行的 Gin + gRPC 示例。

```bash
npx skills add henryzhuhr/agents --agent universal --skill go-app-skeleton
```

#### cpp-app-skeleton

[cpp-app-skeleton](./skills/skeletons/cpp-app-skeleton/SKILL.md) 提供 C++20 + CMake 项目模板，含 Linux 和 Windows 交叉编译预设，支持 CLI、静态库、动态库、可安装 SDK、定时 Worker 和可嵌入引擎。

```bash
npx skills add henryzhuhr/agents --agent universal --skill cpp-app-skeleton
```

#### python-app-skeleton

[python-app-skeleton](./skills/skeletons/python-app-skeleton/SKILL.md) 提供以 uv 管理依赖和锁文件的 Python 项目骨架，先用 `uv init` 初始化，再按同一份骨架选择 CLI、HTTP、Worker、gRPC 或纯库。按需扩展数据库、缓存、消息队列和多包 workspace。

```bash
npx skills add henryzhuhr/agents --agent universal --skill python-app-skeleton
```

### macOS（macos）

#### mac-disk-review

[mac-disk-review](./skills/macos/mac-disk-review/SKILL.md) 只读检查 macOS 内置启动盘，定位空间占用、分析 APFS 快照与缓存，并对比清理前后的可用空间。使用系统自带工具，报告含本机路径，请勿公开。

```bash
npx skills add henryzhuhr/agents --agent universal --skill mac-disk-review
```

### 工作流（workflows）

#### doc-governance

[doc-governance](./skills/workflows/doc-governance/SKILL.md) 用于编写、审阅和整理项目文档，核对规格与实现。Agent 随任务主动补齐使用说明，必要时沿用项目现有文档体系新增页面。技能还提供交接检查、过程资料隔离和只读链接与结构审计。

```bash
npx skills add henryzhuhr/agents --agent universal --skill doc-governance
```

了解哪些知识值得保留、如何交接和处理分歧，参见[文档治理的设计取舍](docs/doc-governance-design.md)。有关自动维护的适用范围和验证结果，参见[文档治理评估](docs/doc-governance-evaluation.md)。
