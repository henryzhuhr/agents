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

- [go-app-skeleton](skills/skeletons/go-app-skeleton/SKILL.md) 创建和审查 Go 项目骨架。
- [cpp-app-skeleton](skills/skeletons/cpp-app-skeleton/SKILL.md) 创建和审查使用 CMake 的 C++20 项目骨架。
- [python-app-skeleton](skills/skeletons/python-app-skeleton/SKILL.md) 创建和审查用 uv 管理的 Python 项目骨架。

### macOS

- [mac-disk-review](skills/macos/mac-disk-review/SKILL.md) 只读分析启动盘空间占用。报告含本机路径，请勿公开。

### 工作流

- [doc-governance](skills/workflows/doc-governance/SKILL.md) 维护和审阅项目文档。[使用指南](docs/workflows/doc-governance/README.md)
