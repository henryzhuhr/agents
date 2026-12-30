# Agents

## 快速开始

查看可用技能。

```bash
npx skills add henryzhuhr/agents --list
```

以 `doc-governance` 为例，安装其他技能时替换命令末尾的技能名。

```bash
npx skills add henryzhuhr/agents --agent universal --skill doc-governance
```

## 技能列表

### 项目骨架

#### 🐹 Go 项目骨架 · go-app-skeleton

创建和审查 Go 项目骨架。

> [SKILL.md](skills/skeletons/go-app-skeleton/SKILL.md)

#### ⚙️ C++ 项目骨架 · cpp-app-skeleton

创建和审查使用 CMake 的 C++20 项目骨架。

> [SKILL.md](skills/skeletons/cpp-app-skeleton/SKILL.md)

#### 🐍 Python 项目骨架 · python-app-skeleton

创建和审查用 uv 管理的 Python 项目骨架。

> [SKILL.md](skills/skeletons/python-app-skeleton/SKILL.md)

### macOS

#### 💽 macOS 磁盘分析 · mac-disk-review

只读分析启动盘空间占用。报告含本机路径，请勿公开。

> [SKILL.md](skills/macos/mac-disk-review/SKILL.md)

### 工作流

#### 📚 文档治理 · doc-governance

改完代码自动同步使用说明，帮你查文档和实现有没有对不上、链接有没有失效，把 Agent 草稿和正式文档分开，换人或新开会话也能直接接手。

- **项目知识与 Agent 记忆分开**：长期说明放在项目共享入口，Agent 草稿按协作范围隔离存放（不提交、丢了也不影响项目）；多 Agent 并行时各自维护局部文档与独占临时目录，共享入口统一收口。
- **随变化主动维护，准确够用就停**：只伴随代码、接口、配置或流程变更同步更新，纯调研和规划默认不改正式文档，不堆重复总结。
- **以“脱离对话也能独立接手”衡量质量**：同一事实尽量只在一处维护，保留关键决策的背景与演变，确保换人、换设备或新开会话只看交付物就能上手和验收。

> [SKILL.md](skills/workflows/doc-governance/SKILL.md) · [使用指南](docs/workflows/doc-governance/README.md) · [设计取舍](docs/workflows/doc-governance/design.md)
